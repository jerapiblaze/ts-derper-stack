# Deployment

## Build from Source

The current `Dockerfile` relies on BuildKit features:

- `# syntax=docker/dockerfile:1.7`
- `RUN --mount=type=cache,...`

For a local source build:

```bash
docker buildx build --load --target runtime -t ts-derper-stack:test .
```

The Tailscale source code is locked by [`tailscale-version.txt`](../tailscale-version.txt)
and [`tailscale-commit.txt`](../tailscale-commit.txt). The build verifies that
the release tag resolves to the locked commit.

To test a different upstream release, provide both values:

```bash
docker buildx build --load --target runtime -t ts-derper-stack:test \
  --build-arg TS_VERSION=vX.Y.Z \
  --build-arg TS_COMMIT=COMMIT_SHA .
```

Providing only one argument fails the build. To build with the repository
Compose setup:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up --build -d derper
```

If you use `docker build` instead of `buildx`, enable BuildKit in Docker.

For public network deployments, it is recommended to bind to standard ports and use a domain-based SSL/TLS certificate:

```bash
docker run -d \
--name derper \
-e DERP_ADDR=:443 \
-e DERP_HTTP_PORT=80 \
-e DERP_STUN_PORT=3478 \
-e DERP_HOSTNAME=derp.example.com \
-e DERP_AUTH_MODE=verify-client-url \
-e DERP_VERIFY_CLIENT_URL=https://headscale.example.com/verify \
-e DERP_VERIFY_CLIENT_URL_FAIL_OPEN=false \
-p 80:80/tcp \
-p 443:443/tcp \
-p 3478:3478/udp \
-v derper-data:/var/lib/derper \
-v derper-certs:/var/cache/derper-certs \
ghcr.io/jerapiblaze/ts-derper-stack:latest
```

## Docker Compose Usage

### Local DERP-only Deployment

```bash
docker compose pull derper
docker compose up -d derper
```

### Local Integration Testing with URL Verification

```bash
DERP_AUTH_MODE=verify-client-url \
DERP_VERIFY_CLIENT_URL=http://client-verify:8080/verify \
DERP_VERIFY_CLIENT_URL_FAIL_OPEN=false \
docker compose --profile verify-url up --build -d
```

### Local Deployment with Embedded `tailscaled`

```bash
docker compose pull derper

DERP_AUTH_MODE=verify-clients \
TAILSCALED_RUN=auto \
TAILSCALE_AUTH_KEY=tskey-xxxxx \
docker compose up -d derper
```

### IP-only Deployment + Custom Port Example

If you do not have a domain name and simply want to run a DERP instance using a public IP address and a custom port, you can refer to the following:

- [examples/docker-compose.ip-custom-port.yml](../examples/docker-compose.ip-custom-port.yml)

Example content:

```yaml
services:
derper:
image: ghcr.io/jerapiblaze/ts-derper-stack:latest
container_name: ts-derper-ip-custom-port
restart: unless-stopped
environment:
DERP_ADDR: ":5443"
DERP_HTTP_PORT: "-1"
DERP_STUN_PORT: "3479"
DERP_AUTH_MODE: "none"
DERP_CERT_MODE: "manual"
DERP_HOSTNAME: "203.0.113.10"
ports:
- "5443:5443/tcp"
- "3479:3479/udp"
volumes:
- ./compose-data/derper:/var/lib/derper
- ./compose-data/certs:/var/cache/derper-certs
```

To start:

```bash
docker compose -f ../examples/docker-compose.ip-custom-port.yml up -d
```

Notes:

- Replace `203.0.113.10` with your server's public IP address.
- This configuration uses `5443/tcp` as the primary DERP port and `3479/udp` as the STUN port.
- When `DERP_CERT_MODE=manual` and `DERP_HOSTNAME` is an IP address, `derper` will automatically generate a self-signed certificate for that IP in `/var/cache/derper-certs` upon its first launch.
- This mode is suitable for testing, internal networks, or scenarios involving custom DERPMap configurations in Headscale; it is not intended for use as a default solution for the public internet.
- If clients need to verify this self-signed certificate, you must specify `CertName` in your DERPMap, in addition to `HostName` and `DERPPort`. Upon the first launch, `derper` will output a `tailcfg.DERPNode` JSON snippet in its logs, which you can copy and use for your configuration. ### Pure IP + Custom Port + `verify-clients`

If you wish to deploy using a pure IP address while also enabling `verify-clients`, please refer to the following:

- [examples/docker-compose.ip-custom-port-verify-clients.yml](../examples/docker-compose.ip-custom-port-verify-clients.yml)

Example content:

```yaml
services:
derper:
image: ghcr.io/jerapiblaze/ts-derper-stack:latest
container_name: ts-derper-ip-verify-clients
restart: unless-stopped
environment:
DERP_ADDR: ":5443"
DERP_HTTP_PORT: "-1"
DERP_STUN_PORT: "3479"
DERP_AUTH_MODE: "verify-clients"
DERP_CERT_MODE: "manual"
DERP_HOSTNAME: "203.0.113.10"
TAILSCALED_RUN: "auto"
TAILSCALE_AUTH_KEY: "tskey-xxxxxxxx"
TAILSCALE_LOGIN_SERVER: "https://headscale.example.com"
TAILSCALE_HOSTNAME: "derper-ip-node"
ports:
- "5443:5443/tcp"
- "3479:3479/udp"
volumes:
- ./compose-data/derper:/var/lib/derper
- ./compose-data/tailscale:/var/lib/tailscale
- ./compose-data/certs:/var/cache/derper-certs
```

To start:

```bash
docker compose -f ../examples/docker-compose.ip-custom-port-verify-clients.yml up -d
```

Notes:

- The difference between this example and the previous pure IP example is the explicit enablement of `DERP_AUTH_MODE=verify-clients`. - `TAILSCALED_RUN=auto` (the default value) launches an embedded `tailscaled` instance in `verify-clients` mode; this value is explicitly included in the example for clarity.
- `TAILSCALE_AUTH_KEY` is used for the initial automatic join to the tailnet.
- `TAILSCALE_LOGIN_SERVER` must be updated to point to your own Headscale or Tailscale control plane address.
- If you are not performing an initial setup and instead wish to reuse an existing `tailscaled` state, you can omit `TAILSCALE_AUTH_KEY` while keeping the `/var/lib/tailscale` persistent volume. ### Reusing the Host's `tailscaled`

If `tailscaled` is already running on the host machine and you would like `derper` to reuse the host's LocalAPI socket, please refer to:

- [examples/docker-compose.host-tailscaled.yml](../examples/docker-compose.host-tailscaled.yml)

Example configuration:

```yaml
services:
derper:
image: ghcr.io/jerapiblaze/ts-derper-stack:latest
container_name: ts-derper-host-tailscaled
restart: unless-stopped
environment:
DERP_ADDR: ":5443"
DERP_HTTP_PORT: "-1"
DERP_STUN_PORT: "3479"
DERP_AUTH_MODE: "verify-clients"
DERP_CERT_MODE: "manual"
DERP_HOSTNAME: "203.0.113.10"
TAILSCALED_RUN: "false"
TAILSCALED_SOCKET_PATH: "/var/run/tailscale/tailscaled.sock"
ports:
- "5443:5443/tcp"
- "3479:3479/udp"
volumes:
- /var/run/tailscale:/var/run/tailscale
- ./compose-data/derper:/var/lib/derper
- ./compose-data/certs:/var/cache/derper-certs
```

To start:

```bash
docker compose -f ../examples/docker-compose.host-tailscaled.yml up -d
```

Notes:

- This example does not launch a new `tailscaled` instance inside the container, as `TAILSCALED_RUN` is explicitly set to `false`.
- The container accesses the host's `tailscaled.sock` directly by mounting the `/var/run/tailscale` directory. - The `tailscaled` daemon on the host machine must be running correctly and already joined to the target tailnet.
- **Strict Prerequisite:** The `tailscaled` instance on the host must use the **exact same Tailscale Git revision** as the `derper` instance inside the container image; matching the release version number alone is insufficient. The system compares the revision found in `/usr/local/share/tailscale.revision` within the image against the build revision of the host's binary. If they do not match, the `tailscaled` binary embedded within the image is used instead.
