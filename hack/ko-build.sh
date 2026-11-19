#!/usr/bin/env bash
# Build distroless non-root operator image with ko; sign with cosign in CI.
# The API image must go through `make ko-build-api` so the Vite build is embedded.
# A bare `ko build ./cmd/api` embeds the placeholder page instead.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
export KO_DOCKER_REPO="${KO_DOCKER_REPO:-ko.local}"
IMG="$(ko build ./cmd --bare)"
echo "built operator: $IMG"
make ko-build-api
echo "built api via ko-build-api"
if command -v cosign >/dev/null 2>&1; then
  echo "cosign sign placeholder: cosign sign $IMG && cosign sign \${API_IMG}  # enable in CI with keyless/OIDC"
fi
