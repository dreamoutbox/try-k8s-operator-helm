#!/usr/bin/env bash
# Shared helper: resolves a Go module version from go.mod, honoring replace directives.
#
# Usage:
#   source "$(dirname "${BASH_SOURCE[0]}")/shared/gomod-version.sh"
#   ver="$(gomod_version sigs.k8s.io/controller-runtime)"

gomod_version() {
  local module="$1"
  go list -m -f '{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}' "${module}" 2>/dev/null
}
