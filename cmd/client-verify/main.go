// Package main implements the verify command for the ts-derper-stack project.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type verifyRequest struct {
	NodePublic string `json:"NodePublic"`
}

type verifyResponse struct {
	Allow bool `json:"Allow"`
}

const (
	defaultFetchInterval = 5 * time.Minute
	defaultHTTPTimeout   = 10 * time.Second
	defaultAPIURL        = "https://api.tailscale.com/api/v2/tailnet/-/devices"
	defaultPort          = "8080"
)

var (
	nodeKeysMu sync.RWMutex
	httpClient = &http.Client{Timeout: defaultHTTPTimeout}
)

// main starts the verification server and its node-key refresh worker.
func main() {
	// initialize node keys map
	nodeKeys := make(map[string]string)

	// determine operate mode and fetch configuration from environment variables
	operateMode := strings.TrimSpace(os.Getenv("VERIFY_TS_FETCH_MODE")) // either apikeys or nodekeys or none
	if operateMode == "" {
		operateMode = "apikeys"
	}
	apiKeysValue := strings.TrimSpace(os.Getenv("VERIFY_TS_APIKEYS"))
	if apiKeysValue == "" {
		apiKeysValue = strings.TrimSpace(os.Getenv("DERP_TS_APIKEYS"))
	}
	apiKeys := strings.Split(apiKeysValue, ",")
	nodeKeysPrefill := strings.TrimSpace(os.Getenv("VERIFY_LISTED_NODE_KEYS"))
	fetchInterval := strings.TrimSpace(os.Getenv("VERIFY_TS_FETCH_INTERVAL"))
	if fetchInterval == "" {
		fetchInterval = defaultFetchInterval.String()
	}
	port := strings.TrimSpace(os.Getenv("VERIFY_PORT"))
	if port == "" {
		port = defaultPort
	}
	apiEndpoint := strings.TrimSpace(os.Getenv("VERIFY_TS_API_ENDPOINT"))
	if apiEndpoint == "" {
		apiEndpoint = strings.TrimSpace(os.Getenv("DERP_TS_API_ENDPOINT"))
	}
	if apiEndpoint == "" {
		apiEndpoint = strings.TrimSpace(os.Getenv("DERP_TS_API_URL"))
	}
	if apiEndpoint == "" {
		apiEndpoint = defaultAPIURL
	}

	// port and fetch interval defaults
	if fetchInterval == "" {
		fetchInterval = defaultFetchInterval.String()
	}
	if port == "" {
		port = defaultPort
	}

	// operate mode validation
	if operateMode != "nodekeys" && operateMode != "apikeys" && operateMode != "none" {
		log.Fatalf("Invalid operate mode: %s", operateMode)
	}

	// prefill node keys from the environment variable VERIFY_LISTED_NODE_KEYS
	// these keys are persistent and manually listed
	prefilledNodeKeys := strings.Split(nodeKeysPrefill, ",")

	// operate mode handling
	// nodekeys mode: add manually listed node keys
	if operateMode == "nodekeys" {
		addPrefilledNodeKeys(nodeKeys, prefilledNodeKeys)
	}
	// apikeys mode: start the node key fetch worker, along with periodic refresh of node keys
	if operateMode == "apikeys" {
		go fetchNodeKeys(nodeKeys, apiKeys, prefilledNodeKeys, apiEndpoint, fetchInterval)
	}
	if operateMode == "none" {
		clear(nodeKeys)
	}

	// setup HTTP handlers
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		// respond with mode, number of node keys, fetch interval, number of API keys, in JSON format
		nodeKeysMu.RLock()
		nodeKeysCount := len(nodeKeys)
		nodeKeysMu.RUnlock()
		resp := map[string]interface{}{
			"mode":            operateMode,
			"node_keys_count": nodeKeysCount,
			"fetch_interval":  fetchInterval,
			"api_keys_count":  len(apiKeys),
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("Failed to encode health response: %v", err)
		}
	})
	if operateMode == "none" {
		mux.HandleFunc("/verify", dummyVerifyHandler)
	} else {
		mux.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
			verifyHandler(w, r, nodeKeys)
		})
	}

	// start the HTTP server
	log.Printf("verify server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

// dummy handler which return true for all verification requests (used for testing).
func dummyVerifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(verifyResponse{Allow: true}); err != nil {
		log.Printf("Failed to encode verification response: %v", err)
	}
}

// verifyHandler handles DERP verification requests.
func verifyHandler(w http.ResponseWriter, r *http.Request, nodeKeys map[string]string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	nodePublic := strings.TrimSpace(req.NodePublic)
	nodeKeysMu.RLock()
	_, allow := nodeKeys[nodePublic]
	nodeKeysMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(verifyResponse{Allow: allow}); err != nil {
		log.Printf("Failed to encode verification response: %v", err)
	}
}

func addPrefilledNodeKeys(nodeKeys map[string]string, prefilledNodeKeys []string) {
	nodeKeysMu.Lock()
	defer nodeKeysMu.Unlock()
	for _, nodekey := range prefilledNodeKeys {
		nodekey = strings.TrimSpace(nodekey)
		if nodekey != "" {
			nodeKeys[nodekey] = "listed"
		}
	}
}

// fetchNodeKeys periodically refreshes node keys associated with configured API keys.
func fetchNodeKeys(nodeKeys map[string]string, apiKeys []string, prefilledNodeKeys []string, apiEndpoint string, fetchInterval string) {
	interval, err := time.ParseDuration(strings.TrimSpace(fetchInterval))
	if strings.TrimSpace(fetchInterval) == "" {
		interval = defaultFetchInterval
	} else if err != nil || interval <= 0 {
		log.Printf("Invalid fetch interval %q, defaulting to %s", fetchInterval, defaultFetchInterval)
		interval = defaultFetchInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		refreshed := make(map[string]string)
		for _, apikey := range apiKeys {
			apikey = strings.TrimSpace(apikey)
			if apikey == "" {
				continue
			}

			nodekeys, err := fetchNodeKeysUsingAPIKey(apikey, apiEndpoint)
			if err != nil {
				log.Printf("Failed to fetch nodekey for configured apikey: %v", err)
				continue
			}
			for _, nodekey := range nodekeys {
				nodekey = strings.TrimSpace(nodekey)
				if nodekey == "" {
					continue
				}
				refreshed[nodekey] = apikey
			}
		}

		addPrefilledNodeKeys(refreshed, prefilledNodeKeys)
		nodeKeysMu.Lock()
		clear(nodeKeys)
		for nodekey, apikey := range refreshed {
			nodeKeys[nodekey] = apikey
		}
		nodeKeysMu.Unlock()

		<-ticker.C
	}
}

func fetchNodeKey(apikey string, apiEndpoint string) (string, error) {
	nodekeys, err := fetchNodeKeysUsingAPIKey(apikey, apiEndpoint)
	if err != nil {
		return "", err
	}
	if len(nodekeys) == 0 {
		return "", fmt.Errorf("nodekey not found in API response")
	}
	return nodekeys[0], nil
}

// fetchNodeKeysUsingAPIKey uses the read-enabled Tailscale Devices API.
// GET /api/v2/tailnet/-/devices returns the public nodeKey for each device.
func fetchNodeKeysUsingAPIKey(apikey string, apiEndpoint string) ([]string, error) {
	apikey = strings.TrimSpace(apikey)
	if apikey == "" {
		return nil, fmt.Errorf("empty API key")
	}

	req, err := http.NewRequest(http.MethodGet, apiEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create nodekey request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+apikey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch nodekey: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("nodekey API returned HTTP %d", resp.StatusCode)
	}

	var payload map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode nodekey response: %w", err)
	}

	for _, field := range []string{"nodeKey", "nodekey", "NodeKey", "node_key", "NodePublic"} {
		if raw, ok := payload[field]; ok {
			var nodekey string
			if err := json.Unmarshal(raw, &nodekey); err == nil {
				nodekey = strings.TrimSpace(nodekey)
				if nodekey != "" {
					return []string{nodekey}, nil
				}
			}
		}
	}

	if raw, ok := payload["devices"]; ok {
		var devices []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &devices); err == nil {
			nodekeys := make([]string, 0, len(devices))
			for _, device := range devices {
				for _, field := range []string{"nodeKey", "node_key", "NodeKey", "nodekey"} {
					deviceRaw, ok := device[field]
					if !ok {
						continue
					}
					var nodekey string
					if err := json.Unmarshal(deviceRaw, &nodekey); err == nil {
						nodekey = strings.TrimSpace(nodekey)
						if nodekey != "" {
							nodekeys = append(nodekeys, nodekey)
						}
					}
					break
				}
			}
			if len(nodekeys) > 0 {
				return nodekeys, nil
			}
		}
	}

	return nil, fmt.Errorf("nodekey not found in API response")
}
