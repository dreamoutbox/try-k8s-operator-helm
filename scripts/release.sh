#!/usr/bin/env bash
# Bumps chart/Chart.yaml (version and appVersion), lints the chart, creates a
# release commit and annotated git tag (vX.Y.Z), and optionally pushes both.
#
# Usage:
#   ./scripts/release.sh patch
#   ./scripts/release.sh minor
#   ./scripts/release.sh major --push

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"
# shellcheck source=shared/log-step.sh
source "${SCRIPT_DIR}/shared/log-step.sh"

usage() {
  echo "Usage: $0 <major|minor|patch> [--push]" >&2
  exit 1
}

BUMP=""
DO_PUSH="false"

for arg in "$@"; do
  case "${arg}" in
    major|minor|patch)
      if [[ -n "${BUMP}" ]]; then
        echo "error: multiple bump types specified" >&2
        usage
      fi
      BUMP="${arg}"
      ;;
    --push)
      DO_PUSH="true"
      ;;
    -h|--help)
      usage
      ;;
    *)
      echo "error: unknown argument '${arg}'" >&2
      usage
      ;;
  esac
done

if [[ -z "${BUMP}" ]]; then
  usage
fi

ROOT="$(project_root)"
cd "${ROOT}"

CHART_FILE="chart/Chart.yaml"

if [[ -n "$(git status --porcelain)" ]]; then
  echo "error: working tree is not clean; commit or stash changes before releasing" >&2
  exit 1
fi

CURRENT_VERSION="$(awk '/^version:[[:space:]]*/ {print $2; exit}' "${CHART_FILE}")"
if [[ ! "${CURRENT_VERSION}" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
  echo "error: '${CURRENT_VERSION}' in ${CHART_FILE} is not valid X.Y.Z semver" >&2
  exit 1
fi

MAJOR="${BASH_REMATCH[1]}"
MINOR="${BASH_REMATCH[2]}"
PATCH="${BASH_REMATCH[3]}"

case "${BUMP}" in
  major)
    MAJOR=$((MAJOR + 1))
    MINOR=0
    PATCH=0
    ;;
  minor)
    MINOR=$((MINOR + 1))
    PATCH=0
    ;;
  patch)
    PATCH=$((PATCH + 1))
    ;;
esac

NEXT_VERSION="${MAJOR}.${MINOR}.${PATCH}"
NEXT_TAG="v${NEXT_VERSION}"

if git rev-parse -q --verify "refs/tags/${NEXT_TAG}" >/dev/null; then
  echo "error: tag '${NEXT_TAG}' already exists" >&2
  exit 1
fi

log_step "Bumping ${CHART_FILE}: ${CURRENT_VERSION} -> ${NEXT_VERSION}"
sed -i.bak \
  -e "s/^version:[[:space:]]*.*/version: ${NEXT_VERSION}/" \
  -e "s/^appVersion:[[:space:]]*.*/appVersion: \"${NEXT_VERSION}\"/" \
  "${CHART_FILE}"
rm -f "${CHART_FILE}.bak"

log_step "Linting Helm chart"
helm lint ./chart

log_step "Committing and tagging ${NEXT_TAG}"
git add "${CHART_FILE}"
git commit -m "chore(release): ${NEXT_TAG}"
git tag -a "${NEXT_TAG}" -m "${NEXT_TAG}"

if [[ "${DO_PUSH}" == "true" ]]; then
  log_step "Pushing commit and tag ${NEXT_TAG}"
  git push origin HEAD "${NEXT_TAG}"
else
  echo "Created commit and tag '${NEXT_TAG}'."
  echo "Push to trigger CI:"
  echo "  git push origin HEAD ${NEXT_TAG}"
fi
