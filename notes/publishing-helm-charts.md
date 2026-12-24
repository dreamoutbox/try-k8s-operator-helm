# Publishing a Helm Chart

**Date:** 2026-12-24

## Summary
There are two main ways to publish a Helm chart for others to install: pushing it
to an **OCI container registry** (recommended) or hosting a classic **HTTP Helm
repository** (`.tgz` packages plus `index.yaml`). For an operator chart like
`./chart` (`try-k8s-operator-helm`), you must also publish the operator container
image to a reachable registry before others can install it.

## Key points
- **OCI registry (recommended):** Supported natively in Helm 3/4 via registries
  such as GHCR (`ghcr.io`), Docker Hub, ECR, or Harbor. No `index.yaml` or
  `helm repo add` is needed; users install directly from an `oci://` URI.
- **Classic HTTP repository:** Host packaged `.tgz` archives and an `index.yaml`
  on static storage (e.g., GitHub Pages or S3/object storage). Users subscribe
  with `helm repo add` and `helm repo update`.
- **Versioning:** Bump `version` in `chart/Chart.yaml` (SemVer) for every chart
  change; registries reject or overwrite duplicate tags. Bump `appVersion` when
  the operator image version changes.
- **Operator image dependency:** `chart/values.yaml` currently points to the
  local image `try-k8s-operator-helm:latest`. Push the image to a public/shared
  registry (e.g., `ghcr.io/dreamoutbox/try-k8s-operator-helm:0.1.0`) and update
  `image.repository` and `image.tag` before releasing.
- **Discoverability (optional):** Submit the published repo or OCI chart to
  Artifact Hub (`artifacthub.io`) so others can search and read values docs.

## Code / commands

### 1. Validate and package the chart

Lint the chart structure and templates before packaging:

```bash
helm lint ./chart
```

Render templates locally to sanity-check the output:

```bash
helm template try-k8s-operator-helm ./chart
```

Package `./chart` into `try-k8s-operator-helm-0.1.0.tgz`:

```bash
helm package ./chart
```

### 2. Option A — Publish to an OCI registry (recommended, e.g., GHCR)

Log in to the OCI registry (use a token with `write:packages` for GHCR):

```bash
helm registry login ghcr.io --username dreamoutbox
```

Push the packaged `.tgz` archive to an OCI path:

```bash
helm push try-k8s-operator-helm-0.1.0.tgz oci://ghcr.io/dreamoutbox/charts
```

How others install your chart from OCI:

```bash
helm install try-k8s-operator-helm \
  oci://ghcr.io/dreamoutbox/charts/try-k8s-operator-helm \
  --version 0.1.0
```

### 3. Option B — Host a classic HTTP Helm repo (e.g., GitHub Pages)

Generate or update `index.yaml` for a directory holding your `.tgz` files:

```bash
helm repo index ./docs --url https://dreamoutbox.github.io/try-k8s-operator-helm
```

Commit `index.yaml` and the `.tgz` files to the branch/folder served by GitHub
Pages (or upload them to any static HTTP host). For automation, use GitHub
Actions with `helm/chart-releaser-action`.

How others add and install from a classic Helm repo:

```bash
helm repo add <repo-alias> https://dreamoutbox.github.io/try-k8s-operator-helm
```

Refresh the local chart index cache:

```bash
helm repo update
```

Install the chart from the added repo:

```bash
helm install try-k8s-operator-helm <repo-alias>/try-k8s-operator-helm \
  --version 0.1.0
```

### 4. Note on CRDs for consumers

CRDs in `chart/crds/` are installed automatically on `helm install`, but Helm
does not upgrade or delete them on `helm upgrade` / `helm uninstall`. Document
manual CRD upgrade and deletion commands in your README.

## Open questions / next steps
- Decide whether to publish via GHCR OCI (`oci://ghcr.io/dreamoutbox/charts`) or
  GitHub Pages (`helm/chart-releaser-action`).
- Update `chart/values.yaml` `image.repository` and `image.tag` to a pushed
  registry image instead of local `try-k8s-operator-helm:latest`.
- Add a GitHub Actions release workflow to build/push the image and chart
  together on version tags.
- Optional: register the published chart on Artifact Hub.
