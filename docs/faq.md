# FAQ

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
