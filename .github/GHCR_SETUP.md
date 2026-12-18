# GHCR (GitHub Container Registry) Setup for GitHub Actions

## Overview

KubeOpenCode uses GitHub Container Registry (ghcr.io) for all container images and Helm charts.
GitHub Actions authenticates automatically using `GITHUB_TOKEN` — no external secrets needed.

The workflows publish under the **repository owner** (`IMG_ORG: ${{ github.repository_owner }}`),
so this fork publishes to `ghcr.io/mattr7m/...`, not upstream's `ghcr.io/kubeopencode/...`.

## Repositories

| Image | Description |
|-------|-------------|
| `ghcr.io/<owner>/kubeopencode` | Unified binary: controller, server (web UI), git-init, context-init |
| `ghcr.io/<owner>/kubeopencode-agent-opencode` | OpenCode CLI init container |
| `ghcr.io/<owner>/kubeopencode-agent-devbox` | Universal development environment |
| `ghcr.io/<owner>/kubeopencode-agent-attach` | Lightweight attach image for server-mode |
| `ghcr.io/<owner>/helm-charts/kubeopencode` | Helm chart (OCI) |

The fork only needs its own `kubeopencode` image: the chart uses it for the controller, the
server and the system init containers. The agent images can stay upstream's.

## Workflows

| Workflow | Trigger | Publishes |
|----------|---------|-----------|
| `pr.yaml` | pull request to `main` | nothing (unit, integration and e2e tests) |
| `push.yaml` | push to `main` | changed images as `:latest` and `:<sha>`, and the chart |
| `release.yaml` | tag `v*` | all images as `:<tag>` and `:latest`, the chart, a GitHub Release |
| `manual-build.yaml` | `workflow_dispatch` | selected images and the chart |
| `weekly-full-build.yaml` | Mondays, `workflow_dispatch` | all images as `:latest` (base-image refresh) |

Upstream's maintenance bots (auto-merge of dependabot PRs, stale-PR closing, website deploy) are
removed in this fork: every PR here gets a human review.

## Fork releases

Fork releases are tagged `v<upstream>-tr5k.<n>`, e.g. `v0.1.9-tr5k.1`.

1. In a PR, set `charts/kubeopencode/Chart.yaml` `appVersion` to the tag (`release.yaml` checks
   that they match).
2. After it merges, push the tag on `main`. `release.yaml` tests, builds
   `ghcr.io/<owner>/kubeopencode:<tag>` and creates the GitHub Release.
3. Record the image digest from the workflow run and pin it in the cluster's Helm values
   (`controller.image`).

## Package visibility

New packages are **private**. A cluster pulling a private package needs an image-pull Secret
(`imagePullSecrets` in the chart values). Making a package public is a deliberate decision, not
a setup step.

## GitHub Actions Authentication

CI workflows use the built-in `GITHUB_TOKEN` — no manual secret setup required:

```yaml
- name: Login to GHCR
  uses: docker/login-action@v4
  with:
    registry: ghcr.io
    username: ${{ github.actor }}
    password: ${{ secrets.GITHUB_TOKEN }}
```

Jobs that push images need these permissions:

```yaml
permissions:
  contents: read
  packages: write
```

## Helm OCI Registry

```bash
# Login (for manual push)
echo "$GITHUB_TOKEN" | helm registry login ghcr.io -u USERNAME --password-stdin

# Pull chart
helm pull oci://ghcr.io/<owner>/helm-charts/kubeopencode --version <version>
```
