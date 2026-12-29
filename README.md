# ts-derper-stack

[中文](zh-cn.README.md)

A repository for building custom DERP relay images containing `tailscaled`, `tailscale`, and `derper`. It includes a local Docker Compose setup for debugging and a GitHub Actions workflow for multi-architecture image publishing.

Too long? Use [Quick Start](docs/quickstart.md) or the
[Client Verify with Predefined API Keys](docs/client-verify-apikeys.md) guide.

The image is auto-updated every 28 days, or manually whenever the bundled version has vulunbility, but there is no guarantee.

## Features

- Builds `tailscaled`, `tailscale`, and `derper` from the same Tailscale Git revision, ensuring compliance with the `--verify-clients` requirement that all components share the same revision.
- A single image supports:
- `verify-clients`: Relies on an embedded `tailscaled` instance within the same container, or an existing socket mounted from the same Pod/host. 
- `verify-client-url`: Allows direct integration with the `/verify` endpoint of Headscale.
- Supports deployment on standard or custom ports.
- Includes a Docker Compose environment for local testing.
- Provides GitHub Actions for automated building and pushing of multi-architecture images (`linux/amd64` and `linux/arm64`).

## Image Registry and Tags

It is recommended to use the images hosted on the GitHub Container Registry:

```bash
docker pull ghcr.io/jerapiblaze/ts-derper-stack:latest
```

Image name:

```text
jerapiblannett/ts-derper-stack
```

Common tags:

| Tag | Description |
| --- | --- |
| `latest` | The latest successfully built image from the default branch. |
| `vX.Y.Z` | Corresponds to an upstream Tailscale release; published only during official release syncs or when `publish=true` is manually selected on the default branch. The default version to build is determined by [`tailscale-version.txt`](tailscale-version.txt). |
| `main` | Build result from the default branch. |
| `sha-*` | A traceable build result corresponding to a specific Git commit. | |

Run a standard-port DERP instance quickly:

```bash
docker run -d \
--name derper \
--restart unless-stopped \
-e DERP_ADDR=:443 \
-e DERP_HTTP_PORT=80 \
-e DERP_STUN_PORT=3478 \
-e DERP_HOSTNAME=derp.example.com \
-p 80:80/tcp \
-p 443:443/tcp \
-p 3478:3478/udp \
-v derper-data:/var/lib/derper \
-v derper-certs:/var/cache/derper-certs \
ghcr.io/jerapiblaze/ts-derper-stack:latest
```

## Directory Structure

```text
.
├── .gitattributes
├── .github/workflows/docker.yml
├── .github/workflows/sync-tailscale-release.yml
├── cmd/client-verify
├── docker-compose.build.yml
├── docker-compose.tls.yml
├── docker-compose.yml
├── Dockerfile
├── examples/docker-compose.host-tailscaled.yml
├── examples/docker-compose.ip-custom-port.yml
├── examples/docker-compose.ip-custom-port-verify-clients.yml
├── scripts/entrypoint.sh
├── tailscale-commit.txt
└── tailscale-version.txt
```

## Quick Start

### 0. Build the Image

The current `Dockerfile` relies on BuildKit features:

- `# syntax=docker/dockerfile:1.7`
- `RUN --mount=type=cache,...`

For local builds, it is recommended to use:

```bash
docker buildx build --load --target runtime -t ts-derper-stack:test .
```

The Tailscale source code used for the default build is specified in [`tailscale-version.txt`](tailscale-version.txt). Locked in conjunction with [`tailscale-commit.txt`](tailscale-commit.txt): the build process verifies that the release tag resolves to this specific commit, preventing the source code from changing silently if an upstream tag is moved. The container image includes the following files: `/usr/local/share/tailscale.version`, `/usr/local/share/tailscale.revision`, and `/usr/local/share/tailscale.commit`.

If you need to test a different upstream release, you must provide both the version and the corresponding 40-character Git commit hash. For example:

```bash
docker buildx build --load --target runtime -t ts-derper-stack:test \
--build-arg TS_VERSION=vX.Y.Z \
--build-arg TS_COMMIT=COMMIT_SHA .
```

Providing only one of these arguments will cause the build to fail. Do not modify the default locked values ​​in the `Dockerfile` or `docker-compose.yml` files.

If you are using `docker build` instead of `buildx`, ensure that BuildKit is enabled in your local Docker environment.

### 1. Launching Locally with Custom Ports

The root `docker-compose.yml` uses `3340/tcp` and `3478/udp` by default. This avoids conflicts with ports `80/443` on the host machine and allows for local smoke testing over plain HTTP.
By default, the setup uses an image from the GitHub Container Registry: `ghcr.io/jerapiblaze/ts-derper-stack:latest`. ```bash
docker compose pull derper
docker compose up -d derper
curl -i http://127.0.0.1:3340/generate_204
```

If you only wish to pull the remote image without building it locally, you can simply use:

```bash
docker pull ghcr.io/jerapiblaze/ts-derper-stack:latest
docker compose pull derper
docker compose up -d derper
```

If you prefer to build from local source code, include the `docker-compose.build.yml` override file:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up --build -d derper
```

### 1.1 Startup with Standard Ports and TLS/ACME

For production environments, use the TLS override file. This shifts the main DERP port to `443`, enables HTTP `80` (for ACME HTTP-01), and maps the necessary ports: `80/tcp`, `443/tcp`, and `3478/udp`. Run the following command once your DNS is configured to point to this host:

```bash
DERP_HOSTNAME=derp.example.com \
DERP_CERT_MODE=letsencrypt \
docker compose -f docker-compose.yml -f docker-compose.tls.yml up -d derper
```

`DERP_HOSTNAME` must be a domain name that resolves to this host from the public internet; do not use a raw IP address when using TLS/ACME mode. The TLS override file includes HTTPS-based health checks, so there is no need to manually modify the port mappings or probes in the base Compose file.

### 2. Local Testing of `verify-client-url`

The repository includes a verification service to resolve Tailscale node keys through API keys. Before starting it, set `DERP_TS_APIKEYS` in `.env` to one or more read-enabled Tailscale API access tokens, separated by commas. The debugging command must explicitly enable URL verification, select API-key fetch mode, and be set to "fail-closed":

```bash
DERP_AUTH_MODE=verify-client-url \
DERP_VERIFY_CLIENT_URL=http://client-verify:8080/verify \
DERP_VERIFY_CLIENT_URL_FAIL_OPEN=false \
VERIFY_TS_FETCH_MODE=apikeys \
docker compose --profile verify-url up --build -d
```

Compose defaults `VERIFY_TS_FETCH_MODE` to `none`, which admits every client even when fail-open is disabled. Each token can list devices through `GET /api/v2/tailnet/-/devices`. The verifier refreshes node keys periodically using `DERP_TS_FETCH_INTERVAL` (default `5m`) and optionally uses `DERP_TS_API_URL` for a custom Tailscale API endpoint.

### 3. Enabling `verify-clients`

`verify-clients` requires `derper` and `tailscaled` to use the same Tailscale Git revision. This is guaranteed when using the embedded mode within the container image; however, it is a strict requirement when reusing an external socket. There are two ways to start the container:

1. With an embedded `tailscaled` instance

```bash
docker run --rm \
-e DERP_ADDR=:443 \
-e DERP_HTTP_PORT=80 \
-e DERP_STUN_PORT=3478 \
-e DERP_HOSTNAME=derp.example.com \
-e DERP_AUTH_MODE=verify-clients \
-e TAILSCALED_RUN=auto \
-e TAILSCALE_AUTH_KEY=tskey-xxxxx \
-p 443:443/tcp \
-p 80:80/tcp \
-p 3478:3478/udp \
ghcr.io/jerapiblaze/ts-derper-stack:latest
```

2. Reusing an existing `tailscaled` socket from the same Pod or host

```bash
docker run --rm \
-e DERP_ADDR=:443 \
-e DERP_HTTP_PORT=80 \
-e DERP_STUN_PORT=3478 \
-e DERP_HOSTNAME=derp.example.com \
-e DERP_AUTH_MODE=verify-clients \
-e TAILSCALED_RUN=false \
-e TAILSCALED_SOCKET_PATH=/var/run/tailscale/tailscaled.sock \
-p 443:443/tcp \
-p 80:80/tcp \
-p 3478:3478/udp \
-v /var/run/tailscale:/var/run/tailscale \
ghcr.io/jerapiblaze/ts-derper-stack:latest
```

Reusing an external `When using `tailscaled` on the host machine or within the same Pod, the binary must have the **exact same Tailscale Git revision** as the `derper` binary inside the container image; simply matching the release version number is insufficient. Please verify that the Git revision in `/usr/local/share/tailscale.revision` (inside the image) matches the build revision of your external `tailscaled`. If you cannot confirm this, use the `tailscaled` binary embedded within the image.

## Environment Variables

The table below describes the variables supported by the container entrypoint. All these variables can be passed when using `docker run -e`. The root `docker-compose.yml` only forwards the variables listed in the "Compose Variables" section; any other image-specific variables must be added to the `environment` section via a custom Compose override file—otherwise, settings defined in the host environment will not be passed into the container.

### DERP-Related Variables

| Variable | Default Value | Description |
| --- | --- | --- |
| `DERP_PORT` | `443` | The primary listening port for DERP. If `DERP_ADDR` is not set, this is used to construct the address `:${DERP_PORT}`. The root Compose file uses this as the single source of truth for both the application listening port and the container port mapping. |
| `DERP_ADDR` | `:${DERP_PORT}` | The listening address for `derper -a`. If the port is not `443`, it defaults to plain HTTP. |
| `DERP_HTTP_PORT` | `80` | The HTTP port; set to `-1` to disable it. |
| `DERP_STUN_PORT` | `3478` | The STUN UDP port. |
| `DERP_AUTH_MODE` | `none` | Options: `none`, `verify-clients`, or `verify-client-url`. |
| `DERP_CONFIG_PATH` | `/var/lib/derper/derper.key` | The file path for the DERP private key. |
| `DERP_CERT_MODE` | `letsencrypt` | Corresponds to `derper -certmode`. Setting this to `manual` enables TLS, even when using custom ports. | |
| `DERP_CERT_DIR` | `/var/cache/derper-certs` | Cache directory for Let’s Encrypt certificates. |
| `DERP_HOSTNAME` | Empty | Public-facing hostname. Must be a resolvable domain name if using `:443` or ACME. For IP-only usage with self-signed certificates (manual mode), see the "IP-only + custom port example." |
| `DERP_HOME` | Empty | Home directory; maps to the `derper -home` flag. |
| `DERP_VERIFY_CLIENT_URL` | Empty | Address of the admission controller when using `verify-client-url` mode. |
| `DERP_VERIFY_CLIENT_URL_FAIL_OPEN` | `false` | Whether to allow connections if the URL verification service is unreachable (default is "fail-closed"). Set to `true` only if you explicitly want to allow access when the service is unavailable. |
| `DERP_MESH_PSK_FILE` | Empty | Passed through to the `-mesh-psk-file` flag. |
| `DERP_MESH_WITH` | Empty | Passed through to the `-mesh-with` flag. |
| `DERP_BOOTSTRAP_DNS_NAMES` | Empty | Passed through to the `-bootstrap-dns-names` flag. |
| `DERP_EXTRA_ARGS` | Empty | Additional arguments to pass through to `derper`. |
| `DERP_HEALTHCHECK_URL` | Empty | Overrides the container health check URL; defaults to a value calculated based on `DERP_ADDR` and the TLS mode. |

### Tailscale-related

| Variable | Default Value | Description |
| --- | --- | --- |
| `TAILSCALED_RUN` | `auto` | When set to `auto`, the embedded `tailscaled` will automatically start only if `verify-clients` is enabled. |
| `TAILSCALED_SOCKET_PATH` | `/var/run/tailscale/tailscaled.sock` | Path to the LocalAPI socket. | |
| `TAILSCALED_STATE_DIR` | `/var/lib/tailscale` | Directory for `tailscaled` state. |
| `TAILSCALED_TUN` | `userspace-networking` | Defaults to `userspace-networking` to avoid requiring extra container dependencies like TUN or `NET_ADMIN`. |
| `TAILSCALED_WAIT_TIMEOUT` | `60` | Timeout (in seconds) for waiting on the socket, LocalAPI, and—in `verify-clients` mode—the `BackendState=Running` status. |
| `TAILSCALED_EXTRA_ARGS` | Empty | Additional arguments passed to `tailscaled`. |
| `TAILSCALE_AUTH_KEY` | Empty | Auth key used for automatic `tailscale up` when `tailscaled` is embedded. |
| `TAILSCALE_LOGIN_SERVER` | Empty | Custom control plane URL (e.g., Headscale). |
| `TAILSCALE_HOSTNAME` | Empty | Hostname for `tailscale up --hostname`. |
| `TAILSCALE_UP_EXTRA_ARGS` | Empty | Additional arguments appended to the `tailscale up` command. |

### Compose Variables

The root `docker-compose.yml` forwards the following variables: `DERP_PORT`, `DERP_ADDR`, `DERP_HTTP_PORT`, `DERP_STUN_PORT`, `DERP_AUTH_MODE`, `DERP_VERIFY_CLIENT_URL`, `DERP_VERIFY_CLIENT_URL_FAIL_OPEN`, `DERP_CERT_MODE`, `DERP_HOSTNAME`, `DERP_EXTRA_ARGS`, `DERP_HEALTHCHECK_URL`, `TAILSCALED_RUN`, `TAILSCALE_AUTH_KEY`, `TAILSCALE_LOGIN_SERVER`, `TAILSCALE_HOSTNAME`, `TAILSCALE_UP_EXTRA_ARGS`, and `TAILSCALED_EXTRA_ARGS`. - The base `docker-compose.yml` defaults to `DERP_PORT=3340` and `DERP_HTTP_PORT=-1`. The `docker-compose.tls.yml` override changes these to `DERP_PORT=443` and `DERP_HTTP_PORT=80`, and also sets a default HTTPS health check URL. When changing the primary port in the root `docker-compose.yml`, ensure you update `DERP_PORT`; do not rely solely on changing `DERP_ADDR`, as the container port mappings will otherwise remain tied to the original `DERP_PORT` value.
- `HOST_DERP_TCP_PORT` and `HOST_STUN_PORT` control the host-side port mappings for the primary DERP port and STUN, respectively. The TLS override file additionally supports `HOST_HTTP_PORT`.
- `DERPER_IMAGE` allows for overriding the DERP image, while `CLIENT_VERIFY_IMAGE` overrides the client verification service image. When using `docker-compose.build.yml`, `TS_VERSION` and `TS_COMMIT` serve as a pair of one-time build overrides; if both are left blank, the `Dockerfile` will instead read values ​​from `tailscale-version.txt` and `tailscale-commit.txt`.
- The published client verification image is `ghcr.io/jerapiblaze/ts-derper-client-verify:latest`. When using `docker-compose.build.yml`, `TS_VERSION` and `TS_COMMIT` serve as a pair of one-time build overrides; if both are left blank, the `Dockerfile` will instead read values ​​from `tailscale-version.txt` and `tailscale-commit.txt`.
- The `verify-url` profile passes `DERP_TS_APIKEYS`, `DERP_TS_FETCH_INTERVAL`, `DERP_TS_API_URL`, and `DERP_TS_PORT` to the verification service.
- Variables such as `DERP_CONFIG_PATH`, `DERP_CERT_DIR`, `DERP_HOME`, mesh-related variables, as well as `TAILSCALED_SOCKET_PATH`, `TAILSCALED_STATE_DIR`, `TAILSCALED_TUN`, and `TAILSCALED_WAIT_TIMEOUT`, are not automatically forwarded by the root `docker-compose.yml`. If these variables are required, they must be explicitly added under `services.derper.environment` within your custom `docker-compose` override file. ## Deployment on Standard Ports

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

- [examples/docker-compose.ip-custom-port.yml](examples/docker-compose.ip-custom-port.yml)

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
docker compose -f examples/docker-compose.ip-custom-port.yml up -d
```

Notes:

- Replace `203.0.113.10` with your server's public IP address.
- This configuration uses `5443/tcp` as the primary DERP port and `3479/udp` as the STUN port.
- When `DERP_CERT_MODE=manual` and `DERP_HOSTNAME` is an IP address, `derper` will automatically generate a self-signed certificate for that IP in `/var/cache/derper-certs` upon its first launch.
- This mode is suitable for testing, internal networks, or scenarios involving custom DERPMap configurations in Headscale; it is not intended for use as a default solution for the public internet.
- If clients need to verify this self-signed certificate, you must specify `CertName` in your DERPMap, in addition to `HostName` and `DERPPort`. Upon the first launch, `derper` will output a `tailcfg.DERPNode` JSON snippet in its logs, which you can copy and use for your configuration. ### Pure IP + Custom Port + `verify-clients`

If you wish to deploy using a pure IP address while also enabling `verify-clients`, please refer to the following:

- [examples/docker-compose.ip-custom-port-verify-clients.yml](examples/docker-compose.ip-custom-port-verify-clients.yml)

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
docker compose -f examples/docker-compose.ip-custom-port-verify-clients.yml up -d
```

Notes:

- The difference between this example and the previous pure IP example is the explicit enablement of `DERP_AUTH_MODE=verify-clients`. - `TAILSCALED_RUN=auto` (the default value) launches an embedded `tailscaled` instance in `verify-clients` mode; this value is explicitly included in the example for clarity.
- `TAILSCALE_AUTH_KEY` is used for the initial automatic join to the tailnet.
- `TAILSCALE_LOGIN_SERVER` must be updated to point to your own Headscale or Tailscale control plane address.
- If you are not performing an initial setup and instead wish to reuse an existing `tailscaled` state, you can omit `TAILSCALE_AUTH_KEY` while keeping the `/var/lib/tailscale` persistent volume. ### Reusing the Host's `tailscaled`

If `tailscaled` is already running on the host machine and you would like `derper` to reuse the host's LocalAPI socket, please refer to:

- [examples/docker-compose.host-tailscaled.yml](examples/docker-compose.host-tailscaled.yml)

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
docker compose -f examples/docker-compose.host-tailscaled.yml up -d
```

Notes:

- This example does not launch a new `tailscaled` instance inside the container, as `TAILSCALED_RUN` is explicitly set to `false`.
- The container accesses the host's `tailscaled.sock` directly by mounting the `/var/run/tailscale` directory. - The `tailscaled` daemon on the host machine must be running correctly and already joined to the target tailnet.
- **Strict Prerequisite:** The `tailscaled` instance on the host must use the **exact same Tailscale Git revision** as the `derper` instance inside the container image; matching the release version number alone is insufficient. The system compares the revision found in `/usr/local/share/tailscale.revision` within the image against the build revision of the host's binary. If they do not match, the `tailscaled` binary embedded within the image is used instead.

## GitHub Actions Releases

The workflow file is located at `.github/workflows/docker.yml`. Default behavior:

- For Pull Requests (PRs) and manual triggers from non-default branches: the image is built but not pushed.
- Pushes to the `main` branch or tags matching `v*` trigger a push to `jerapiblannett/ts-derper-stack`. Manual runs will only trigger a release if `publish=true` is explicitly selected on the default branch. The release job utilizes the `release` environment; please configure protection rules—such as required reviewers—in your repository settings before using this for production releases.
- If a Docker Hub repository name is configured, the image will also be pushed to Docker Hub.
- When releasing from the default branch, an additional `latest` tag is pushed.
- Upon pushing to Docker Hub, the repository's `README.md` is synchronized to the `Overview` section on Docker Hub.
- The description on the GHCR image page is populated via OCI labels; the workflow automatically injects the title, description, documentation link, source code link, and the upstream Tailscale version.
- The `docker/build-push-action` is used to build images for `linux/amd64` and `linux/arm64`.
- The build process uses `tailscale-version.txt` and `tailscale-commit.txt` (located in the repository root) as immutable locks for the upstream Tailscale source; the workflow verifies that the specified tag resolves to the defined commit.
- Upstream Tailscale-style image tags (e.g., `vX.Y.Z`) are only applied during synchronized releases or when `publish=true` is manually selected on the default branch; standard pushes to `main` or other repository tags will not overwrite these tags. Additionally, a new file `.github/workflows/sync-tailscale-release.yml` has been added:

- It checks for the latest release of `tailscale/tailscale` every 30 minutes.
- If a new release is detected, it resolves the annotated or lightweight tag to a specific commit, then triggers the build process to create and publish a new image.
- Only after a successful build will `tailscale-version.txt` and `tailscale-commit.txt` be updated within the same Git commit and pushed to the `main` branch.

When manually changing the upstream version to be built, both `tailscale-version.txt` and `tailscale-commit.txt` must be updated together. After running `git ls-remote --tags https://github.com/tailscale/tailscale.git`, prioritize recording the commit associated with `refs/tags/vX.Y.Z^{}` (for lightweight tags, record the commit associated with `refs/tags/vX.Y.Z`).

Required repository Secrets/Variables:

| Type | Name | Purpose |
| --- | --- | --- |
| Secret | `DOCKERHUB_USERNAME` | Docker Hub username. |
| Secret | `DOCKERHUB_TOKEN` | Docker Hub access token (using an account password is not recommended). || Variable | `DOCKERHUB_IMAGE` | Docker Hub image name, e.g., `jerapiblannett/ts-derper-stack`. If left blank, the image will only be pushed to GHCR. |

## FAQ

### All clients are rejected in `verify-clients` mode

Check the following first:

1. Ensure that `derper` and `tailscaled` are built from the exact same Tailscale Git revision (matching release version numbers alone is not sufficient).
2. Verify that `tailscaled` has successfully completed `tailscale up` and joined the target tailnet. The container's health check requires `BackendState=Running`; the mere existence of a socket is not enough to pass the check.
3. Confirm that the DERP client is within the scope of visibility defined by the ACLs for that `tailscaled` instance.

### Connection timeouts in `verify-client-url` mode

Check the following first:

1. Ensure that `DERP_VERIFY_CLIENT_URL` is accessible from within the container.
2. Verify that the `DERP_VERIFY_CLIENT_URL_FAIL_OPEN` setting aligns with your requirements; it defaults to `false`, meaning connections will be rejected if the verification service is unreachable.
3. Ensure that Headscale has the `/verify` endpoint exposed.

### Why are standard ports recommended for production?

The official `derper` documentation recommends opening `80/tcp`, `443/tcp`, and `3478/udp`. Specifically, `443/tcp` is used for DERP/TLS, `80/tcp` is typically used for ACME HTTP-01 challenges, and `3478/udp` is used for STUN.

## References

- Tailscale DERP README: https://github.com/tailscale/tailscale/tree/main/cmd/derper
- Tailscale releases: https://github.com/tailscale/tailscale/releases
- Headscale `/verify` handling logic: https://github.com/juanfont/headscale/blob/main/hscontrol/handlers.go
