#!/usr/bin/env bash
# Build distroless non-root operator image with ko; sign with cosign in CI.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
export KO_DOCKER_REPO="${KO_DOCKER_REPO:-ko.local}"
IMG="$(ko build ./cmd --bare)"
echo "built: $IMG"
if command -v cosign >/dev/null 2>&1; then
  echo "cosign sign placeholder: cosign sign $IMG  # enable in CI with keyless/OIDC"
fi
