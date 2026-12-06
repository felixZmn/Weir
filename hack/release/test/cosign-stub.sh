#!/usr/bin/env bash
# Stand-in for cosign in hack/release/test. Keeps the "signed" references in
# $STUB_SIGNED_FILE. Not used in GitHub Actions: publish.sh ignores COSIGN there.
#
#   sign --yes REF      records REF; fails once for a REF containing
#                       $STUB_FAIL_SIGN_MATCH while $STUB_FAIL_SIGN_FLAG is absent
#   verify REF ...      succeeds only for a recorded REF
set -euo pipefail

: "${STUB_SIGNED_FILE:?}"
touch "$STUB_SIGNED_FILE"

case "${1:-}" in
  sign)
    ref="${*: -1}"
    if [[ -n "${STUB_FAIL_SIGN_MATCH:-}" && "$ref" == *"$STUB_FAIL_SIGN_MATCH"* &&
      -n "${STUB_FAIL_SIGN_FLAG:-}" && ! -e "$STUB_FAIL_SIGN_FLAG" ]]; then
      : >"$STUB_FAIL_SIGN_FLAG"
      echo "stub: signing failed for ${ref}" >&2
      exit 1
    fi
    echo "$ref" >>"$STUB_SIGNED_FILE"
    ;;
  verify)
    ref="${2:?}"
    grep -qxF "$ref" "$STUB_SIGNED_FILE"
    ;;
  *)
    echo "stub: unsupported cosign command $*" >&2
    exit 2
    ;;
esac
