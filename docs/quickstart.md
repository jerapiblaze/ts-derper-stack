# Quick start guide

A quick compose for launching a custom Tailscale `DERP` server on Linux VPS.

Requirements:

- One Linux VPS in any shape/size/..., prefer large bandwidth ones.
- One Public IP, open ports `80/tcp`, `443/tcp` and `3478/udp`.
- One domain, e.g. `derp.example.com`.
- One Tailscale Auth Key, visit [Web Console](https://console.tailscale.com/admin/settings/keys) and use `Generate auth key...`.

Before starting, create your `.env` file.

```text
TAILSCALE_AUTH_KEY=your-auth-key
DERP_HOSTNAME=your.domain.to.vps
```

Recommended `compose.yaml`:

```yaml
services:
  derper:
    image: ghcr.io/jerapiblannett/ts-derper-stack:latest
    platform: linux/arm64
    container_name: tailscale-derper
    restart: unless-stopped

    environment:
      DERP_HOSTNAME: ${DERP_HOSTNAME}
      DERP_ADDR: ":443"
      DERP_HTTP_PORT: "80"
      DERP_STUN_PORT: "3478"

      DERP_CERT_MODE: letsencrypt
      DERP_CERT_DIR: /var/cache/derper-certs

      DERP_AUTH_MODE: verify-clients

      TAILSCALED_RUN: "true"
      TAILSCALED_TUN: userspace-networking
      TAILSCALED_STATE_DIR: /var/lib/tailscale

      TAILSCALE_AUTH_KEY: ${TAILSCALE_AUTH_KEY}
      TAILSCALE_HOSTNAME: derp-server

    ports:
      - "80:80/tcp"
      - "443:443/tcp"
      - "3478:3478/udp"

    volumes:
      - derper-data:/var/lib/derper
      - derper-certs:/var/cache/derper-certs
      - tailscale-state:/var/lib/tailscale

    healthcheck:
      test:
        - CMD-SHELL
        - >
          curl -fsS
          --resolve ${DERP_HOSTNAME}:443:127.0.0.1
          https://${DERP_HOSTNAME}/derp/probe
          >/dev/null || exit 1
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 60s

volumes:
  derper-data:
  derper-certs:
  tailscale-state:
```

After starting the server, update ACLs in [Web Console](https://console.tailscale.com/admin/acls/file):

```json
// ...
"derpMap": {
    "OmitDefaultRegions": false, // Recommended to stays False (True value forces use your DERPs only and ignore Tailscale's default DERPs)
    "Regions": {
        "900": {
            "RegionID":   900, // Any value betwwen 900-999
            "RegionCode": "custom", // Anything
            "RegionName": "Private DERP", // Anything
            "Nodes": [
                {
                "Name":     "your-server-name",
                "RegionID": 900,
                "HostName": "derp.example.com", // Your domain
                "DERPPort": 443,
                "STUNPort": 3478,
                },
            ],
        },
    },
},
// ...
```
