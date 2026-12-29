# Client Verify with Predefined API Keys

This quickstart uses `client-verify` in `apikeys` mode. The service reads
Tailscale API keys from environment variables and periodically builds an allow
list of public node keys.

## Requirements

- Docker and Docker Compose
- One or more Tailscale API keys with read permission for devices
- A public Tailscale node key for each device that may connect

## Configure the environment

Create or update `.env`:

```dotenv
DERP_AUTH_MODE=verify-client-url
DERP_VERIFY_CLIENT_URL=http://client-verify:8080/verify
DERP_VERIFY_CLIENT_URL_FAIL_OPEN=false

VERIFY_TS_FETCH_MODE=apikeys
VERIFY_TS_APIKEYS=tskey-api-read-one,tskey-api-read-two
VERIFY_TS_FETCH_INTERVAL=5m
VERIFY_TS_API_ENDPOINT=https://api.tailscale.com/api/v2/tailnet/-/devices

DERP_HOSTNAME=derp.example.com
DERP_CERT_MODE=letsencrypt
```

Keep API keys out of source control and public Compose files. For a local
deployment, `.env` is sufficient.

## Start the services

```bash
docker compose --profile verify-url up --build -d derper client-verify
```

The published image is
`ghcr.io/jerapiblaze/ts-derper-client-verify:latest`.
To run the released image instead of rebuilding it, set:

```dotenv
CLIENT_VERIFY_IMAGE=ghcr.io/jerapiblaze/ts-derper-client-verify:latest
```

Wait for both health endpoints:

```bash
docker compose exec derper /opt/ts-derper/entrypoint.sh healthcheck
docker compose exec client-verify curl --fail --silent http://localhost:8080/healthz
```

A typical health response is:

```json
{
  "mode": "apikeys",
  "node_keys_count": 2,
  "fetch_interval": "5m",
  "api_keys_count": 2
}
```

## Verify a node

Send the public node key from the DERP admission request:

```bash
docker compose exec client-verify sh -c \
  'curl --fail --silent --header "Content-Type: application/json" \
  --data "{\"NodePublic\":\"nodekey:example\"}" \
  http://localhost:8080/verify'
```

The response is allow-listed only when the key was returned by a configured
Tailscale API key:

```json
{"Allow":true}
```

The service replaces its dynamic allow list after each successful fetch. Keys
from an API key that becomes invalid or inaccessible are removed on the next
refresh.
