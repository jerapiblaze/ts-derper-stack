package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyHandler(t *testing.T) {
	nodeKeys := map[string]string{"nodekey:allowed": "apikey"}

	t.Run("rejects method", func(t *testing.T) {
		response := httptest.NewRecorder()
		verifyHandler(response, httptest.NewRequest(http.MethodGet, "/verify", nil), nodeKeys)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
		}
	})

	t.Run("rejects invalid json", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader("{"))
		verifyHandler(response, request, nodeKeys)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
		}
	})

	for _, test := range []struct {
		name      string
		nodeKey   string
		wantAllow bool
	}{
		{name: "allowed", nodeKey: "nodekey:allowed", wantAllow: true},
		{name: "denied", nodeKey: "nodekey:denied", wantAllow: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader(`{"NodePublic":"`+test.nodeKey+`"}`))
			verifyHandler(response, request, nodeKeys)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			var body verifyResponse
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Allow != test.wantAllow {
				t.Fatalf("Allow = %t, want %t", body.Allow, test.wantAllow)
			}
		})
	}
}

func TestFetchNodeKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-api-key" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"nodeKey":"nodekey:test"}`))
	}))
	defer server.Close()

	t.Setenv("DERP_TS_API_URL", server.URL)
	nodeKey, err := fetchNodeKey("test-api-key", server.URL)
	if err != nil {
		t.Fatalf("fetchNodeKey returned error: %v", err)
	}
	if nodeKey != "nodekey:test" {
		t.Fatalf("nodeKey = %q, want %q", nodeKey, "nodekey:test")
	}
}

func TestFetchNodeKeyRejectsInvalidResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	t.Setenv("DERP_TS_API_URL", server.URL)
	if _, err := fetchNodeKey("invalid-key", server.URL); err == nil {
		t.Fatal("fetchNodeKey accepted an unauthorized response")
	}
}

func TestFetchNodeKeysUsingAPIKeyReadsDevices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer read-token" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"devices":[{"nodeKey":"nodekey:one"},{"nodeKey":"nodekey:two"}]}`))
	}))
	defer server.Close()

	t.Setenv("DERP_TS_API_URL", server.URL)
	nodekeys, err := fetchNodeKeysUsingAPIKey("read-token", server.URL)
	if err != nil {
		t.Fatalf("fetchNodeKeysUsingAPIKey returned error: %v", err)
	}
	if len(nodekeys) != 2 {
		t.Fatalf("nodekey count = %d, want 2", len(nodekeys))
	}
	if nodekeys[0] != "nodekey:one" || nodekeys[1] != "nodekey:two" {
		t.Fatalf("nodekeys = %v, want [nodekey:one nodekey:two]", nodekeys)
	}
}

func TestAddPrefilledNodeKeys(t *testing.T) {
	nodeKeys := make(map[string]string)
	addPrefilledNodeKeys(nodeKeys, []string{" nodekey:one ", "", "nodekey:two"})

	for _, nodeKey := range []string{"nodekey:one", "nodekey:two"} {
		if got, ok := nodeKeys[nodeKey]; !ok || got != "listed" {
			t.Errorf("nodeKeys[%q] = %q, %t", nodeKey, got, ok)
		}
	}
	if len(nodeKeys) != 2 {
		t.Fatalf("nodeKeys has %d entries, want 2", len(nodeKeys))
	}
}

func TestDummyVerifyHandler(t *testing.T) {
	response := httptest.NewRecorder()
	dummyVerifyHandler(response, httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader(`{"NodePublic":"anything"}`)))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body verifyResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.Allow {
		t.Fatal("dummy verifier did not allow request")
	}
}
