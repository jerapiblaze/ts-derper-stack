# ts-derper-stack

A repository for building custom DERP relay images containing `tailscaled`,
`tailscale`, and `derper`. It includes local Docker Compose setups and
GitHub Actions workflows for multi-architecture image publishing.

## Documentation

- [Quick Start](docs/quickstart.md) - launch the published image with Docker Compose
- [Deployment](docs/deployment.md) - standard ports, TLS, Compose, and IP-only examples
- [Configuration](docs/configuration.md) - environment and Compose variables
- [Client Verify with Predefined API Keys](docs/client-verify-apikeys.md) - API-key allowlist setup
- [GitHub Actions Releases](docs/releases.md) - image publishing and release automation
- [FAQ](docs/faq.md) - troubleshooting and references
- [Archived Chinese README](docs/archive/zh-cn.README.md) - no longer maintained

## Image

Pull the latest published image:

```bash
docker pull ghcr.io/jerapiblaze/ts-derper-stack:latest
```

Common tags:

| Tag | Description |
| --- | --- |
| `latest` | Latest successful build from the default branch |
| `vX.Y.Z` | Upstream Tailscale release |
| `main` | Build from the default branch |
| `sha-*` | Build from a specific Git commit |

## Features

- Builds `tailscaled`, `tailscale`, and `derper` from the same Tailscale Git revision.
- Supports `verify-clients` with an embedded or externally mounted `tailscaled` socket.
- Supports `verify-client-url` with a Headscale-compatible verification endpoint.
- Supports standard and custom ports.
- Publishes `linux/amd64` and `linux/arm64` images.
