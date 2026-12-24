#!/usr/bin/env bash
# Sub-stage: downloads and installs the latest Kind binary to /usr/local/bin/kind (intended for CI).
#
# Usage:
#   ./scripts/subs/e2e/install-kind.sh

set -euo pipefail

arch="$(go env GOARCH)"
tmp_bin="$(mktemp)"
trap 'rm -f "${tmp_bin}"' EXIT

curl -fsSL -o "${tmp_bin}" "https://kind.sigs.k8s.io/dl/latest/kind-linux-${arch}"
chmod +x "${tmp_bin}"
sudo mv "${tmp_bin}" /usr/local/bin/kind
kind version
