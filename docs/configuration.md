# Environment Variables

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
- Variables such as `DERP_CONFIG_PATH`, `DERP_CERT_DIR`, `DERP_HOME`, mesh-related variables, as well as `TAILSCALED_SOCKET_PATH`, `TAILSCALED_STATE_DIR`, `TAILSCALED_TUN`, and `TAILSCALED_WAIT_TIMEOUT`, are not automatically forwarded by the root `docker-compose.yml`. If these variables are required, they must be explicitly added under `services.derper.environment` within your custom `docker-compose` override file.
