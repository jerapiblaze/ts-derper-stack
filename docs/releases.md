# GitHub Actions Releases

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
