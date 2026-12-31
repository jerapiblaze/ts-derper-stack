# Quick Start

## Recommended public deployment

This setup runs the published image with HTTPS and client verification using an
embedded Tailscale node. You need Docker and Docker Compose on a public server,
a domain pointing to its public IP, and a
[Tailscale auth key](https://login.tailscale.com/admin/settings/keys). Allow
inbound `80/tcp`, `443/tcp`, and `3478/udp` through the server firewall.

Create a directory for the deployment. In that directory, create `.env`:

```dotenv
DERP_HOSTNAME=derp.example.com
TAILSCALE_AUTH_KEY=tskey-auth-your-key
```

Replace the example values with your domain and auth key. Keep `.env` private
and out of source control.

Create `compose.yaml` in the same directory:

```yaml
services:
  derper:
    image: ghcr.io/jerapiblaze/ts-derper-stack:latest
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

volumes:
  derper-data:
  derper-certs:
  tailscale-state:
```

Start the service and check its status:

```bash
docker compose pull derper
docker compose up -d derper
docker compose ps
docker compose logs derper
```

Once the container is healthy, check the endpoint using your domain:

```bash
curl -i https://derp.example.com/generate_204
```

Add a custom DERP region to your tailnet's
[access control policy](https://login.tailscale.com/admin/acls/file), merging
this `derpMap` into the existing policy rather than replacing it:

```json
"derpMap": {
  "OmitDefaultRegions": false,
  "Regions": {
    "900": {
      "RegionID": 900,
      "RegionCode": "custom",
      "RegionName": "Private DERP",
      "Nodes": [
        {
          "Name": "your-server-name",
          "RegionID": 900,
          "HostName": "derp.example.com",
          "DERPPort": 443,
          "STUNPort": 3478
        }
      ]
    }
  }
}
```

Replace the hostname and node name, and choose an unused region ID. Keeping
`OmitDefaultRegions` set to `false` retains Tailscale's default DERP regions.
Client verification only admits nodes visible to the embedded Tailscale node
under your tailnet policy.

## Local test with Docker Compose

For a local, unauthenticated HTTP smoke test instead, run these commands from
the repository root:

```bash
docker compose pull derper
docker compose up -d derper
curl -i http://127.0.0.1:3340/generate_204
```

Stop the service with `docker compose down`.

## Local test with Docker Run

You can start the same published image directly with Docker:

```bash
docker run -d \
  --name derper \
  --restart unless-stopped \
  -e DERP_ADDR=:3340 \
  -e DERP_HTTP_PORT=-1 \
  -e DERP_STUN_PORT=3478 \
  -p 3340:3340/tcp \
  -p 3478:3478/udp \
  -v derper-data:/var/lib/derper \
  -v derper-certs:/var/cache/derper-certs \
  ghcr.io/jerapiblaze/ts-derper-stack:latest
```

Stop and remove the container:

```bash
docker rm -f derper
```

For additional deployment options, see [Deployment](deployment.md).
