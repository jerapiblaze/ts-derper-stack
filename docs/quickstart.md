# Quick Start

Run the published image with Docker. This local setup uses port `3340/tcp`
and `3478/udp`, so it does not require port `80` or `443`.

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

Verify that the DERP endpoint is responding:

```bash
curl -i http://127.0.0.1:3340/generate_204
```

Stop and remove the container:

```bash
docker rm -f derper
```

For a public deployment with a domain and TLS, or for Compose and
`verify-clients` configurations, continue with [Deployment](deployment.md).
