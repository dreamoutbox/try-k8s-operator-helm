#!/usr/bin/env bash
# Shared helper: prints a formatted stage header line to stdout.
#
# Usage:
#   source "$(dirname "${BASH_SOURCE[0]}")/shared/log-step.sh"
#   log_step "Building operator binary"

log_step() {
  printf '\n==> %s\n' "$1"
}
