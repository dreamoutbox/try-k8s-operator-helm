#!/usr/bin/env bash
# Shared helper: installs a version-pinned Go CLI binary into bin/ and symlinks its base name.
#
# Usage:
#   source "$(dirname "${BASH_SOURCE[0]}")/shared/go-install-tool.sh"
#   go_install_tool "${LOCALBIN}/controller-gen" "sigs.k8s.io/controller-tools/cmd/controller-gen" "v0.22.0"

go_install_tool() {
  local target_bin="$1"
  local pkg_url="$2"
  local version="$3"
  local versioned_bin="${target_bin}-${version}"
  local bin_dir
  bin_dir="$(dirname "${target_bin}")"

  mkdir -p "${bin_dir}"

  if [[ ! -f "${versioned_bin}" ]] || [[ "$(readlink -- "${target_bin}" 2>/dev/null || true)" != "$(realpath "${versioned_bin}")" ]]; then
    local pkg="${pkg_url}@${version}"
    echo "Downloading ${pkg}" >&2
    rm -f "${target_bin}"
    GOBIN="${bin_dir}" go install "${pkg}"
    mv "${bin_dir}/$(basename "${target_bin}")" "${versioned_bin}"
  fi

  ln -sf "$(realpath "${versioned_bin}")" "${target_bin}"
}
