#!/usr/bin/env bash
# Fail if application code imports known IdP-product SDKs.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
PATTERN='github.com/(okta/|auth0/|coreos/go-oidc/keycloak|ory/hydra-client|p2/oauth2|zitadel/oidc/pkg/client/rp)'
# Allow generic coreos/go-oidc; block product-named modules under internal/
if go list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/... ./cmd/... 2>/dev/null | grep -Ei 'okta|auth0/go-auth0|keycloak|onelogin|pingidentity' ; then
  echo "IdP product imports detected in application packages" >&2
  exit 1
fi
echo "ok: no IdP product imports under internal/ cmd/"
