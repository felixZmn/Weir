#!/usr/bin/env bash
# Publish release X.Y.Z: both images, the chart, then the tag and GitHub Release.
# Called from .github/workflows/delivery.yml on main after hack/release/cmd/plan
# decided to release. Usage: publish.sh <version> <decision.json>
#
# Order: images (sha tag, then version tag, signed) -> chart (signed) -> Release.
# Every step is safe to rerun for the same commit. An artifact that exists for
# the version but came from a different commit fails the run and is never changed.
# Nothing here commits to the repository or edits a tracked file.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

version="${1:?usage: publish.sh <version> <decision.json>}"
decision="${2:?usage: publish.sh <version> <decision.json>}"
: "${GITHUB_SHA:?}"
: "${GITHUB_REPOSITORY:?}"

if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "::error::release: ${version@Q} is not a plain MAJOR.MINOR.PATCH version" >&2
  exit 1
fi
if [[ ! -f "$decision" ]]; then
  echo "::error::release ${version}: decision file ${decision@Q} not found" >&2
  exit 1
fi

registry="${REGISTRY:-ghcr.io/felixzmn/weir}"
identity="https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main"
issuer="https://token.actions.githubusercontent.com"
sha_tag="sha-${GITHUB_SHA:0:12}"
tag="v${version}"
registry_host="${registry%%/*}"

# Test seams. They exist so the skip, conflict, and resume behavior can be tested
# against a throwaway registry. They are ignored in GitHub Actions, so a release
# always uses real cosign and a real build.
cosign_bin="cosign"
build_hook=""
if [[ -z "${GITHUB_ACTIONS:-}" ]]; then
  cosign_bin="${COSIGN:-cosign}"
  build_hook="${WEIR_RELEASE_BUILD:-}"
fi

crane_flags=()
helm_flags=()
case "$registry_host" in
  localhost | localhost:* | 127.0.0.1 | 127.0.0.1:*)
    crane_flags+=(--insecure)
    helm_flags+=(--plain-http)
    ;;
esac

step() { echo "==> $*"; }

# fail names the step and artifact that failed (spec FR-029).
fail() {
  echo "::error::release ${version}: $*" >&2
  exit 1
}

# lookup REF prints the digest of REF. Exit 0: found. 3: absent. 1: any other
# error, which must never be read as "absent" because absent leads to a push.
lookup() {
  local ref="$1" out err rc=0
  err="$(mktemp)"
  out="$(crane digest "${crane_flags[@]}" "$ref" 2>"$err")" || rc=$?
  if ((rc == 0)); then
    rm -f "$err"
    printf '%s\n' "$out"
    return 0
  fi
  if grep -qiE 'MANIFEST_UNKNOWN|NAME_UNKNOWN|NOT_FOUND|404|not found' "$err"; then
    rm -f "$err"
    return 3
  fi
  cat "$err" >&2
  rm -f "$err"
  return 1
}

# find_digest REF: prints the digest or an empty string when absent.
find_digest() {
  local ref="$1" digest rc=0
  digest="$(lookup "$ref")" || rc=$?
  case "$rc" in
    0) printf '%s\n' "$digest" ;;
    3) printf '\n' ;;
    *) fail "could not look up ${ref}" ;;
  esac
}

# ensure_signed REF@DIGEST: verify, and sign first when no signature verifies.
# Signing never changes the artifact. The run fails if verification still fails.
ensure_signed() {
  local ref="$1"
  if "$cosign_bin" verify "$ref" --certificate-identity "$identity" \
    --certificate-oidc-issuer "$issuer" >/dev/null 2>&1; then
    echo "signature verified: ${ref}"
    return
  fi
  step "sign ${ref}"
  "$cosign_bin" sign --yes "$ref" || fail "signing failed for ${ref}"
  "$cosign_bin" verify "$ref" --certificate-identity "$identity" \
    --certificate-oidc-issuer "$issuer" >/dev/null || fail "signature does not verify for ${ref}"
  echo "signature verified: ${ref}"
}

# build_image NAME prints the path of a docker image tarball.
build_image() {
  local name="$1" ref tar
  if [[ -n "$build_hook" ]]; then
    "$build_hook" "$name"
    return
  fi
  local labels=() ko_help
  ko_help="$(ko build --help 2>&1 || true)"
  if grep -q -- '--image-label' <<<"$ko_help"; then
    labels=(
      --image-label "org.opencontainers.image.source=https://github.com/${GITHUB_REPOSITORY}"
      --image-label "org.opencontainers.image.revision=${GITHUB_SHA}"
      --image-label "org.opencontainers.image.version=${version}"
    )
  else
    echo "ko has no --image-label; the package is not linked to the repository by label" >&2
  fi
  # ko.local loads the image into the local daemon. ko does not push.
  if [[ "$name" == "operator" ]]; then
    ref="$(KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false "${labels[@]}" | tail -1)" || fail "ko build failed for ${name}"
  else
    make web-build >&2 || fail "web build failed for ${name}"
    ref="$(KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false "${labels[@]}" | tail -1)" || fail "ko build failed for ${name}"
  fi
  [[ -n "$ref" ]] || fail "ko did not print an image reference for ${name}"
  tar="$(mktemp)"
  docker save "$ref" -o "$tar" || fail "docker save failed for ${name}"
  printf '%s\n' "$tar"
}

declare -A image_digest

# publish_image NAME: sha tag first, then the version tag at the same digest.
publish_image() {
  local name="$1"
  local repo="${registry}/${name}"
  local sha_digest ver_digest tar

  step "image ${repo}:${version}"
  sha_digest="$(find_digest "${repo}:${sha_tag}")"
  ver_digest="$(find_digest "${repo}:${version}")"

  if [[ -n "$ver_digest" ]]; then
    if [[ -n "$sha_digest" && "$sha_digest" == "$ver_digest" ]]; then
      echo "identical, skipped: ${repo}:${version} (${ver_digest})"
    else
      fail "${repo}:${version} already exists and was not published from commit ${GITHUB_SHA}; refusing to overwrite it"
    fi
  elif [[ -n "$sha_digest" ]]; then
    echo "resuming from ${repo}:${sha_tag}; not rebuilding"
    crane tag "${crane_flags[@]}" "${repo}@${sha_digest}" "$version" || fail "could not tag ${repo}:${version}"
    ver_digest="$sha_digest"
  else
    tar="$(build_image "$name")" || exit 1
    crane push "${crane_flags[@]}" "$tar" "${repo}:${sha_tag}" >/dev/null || fail "could not push ${repo}:${sha_tag}"
    rm -f "$tar"
    sha_digest="$(find_digest "${repo}:${sha_tag}")"
    [[ -n "$sha_digest" ]] || fail "${repo}:${sha_tag} is missing after push"
    crane tag "${crane_flags[@]}" "${repo}@${sha_digest}" "$version" || fail "could not tag ${repo}:${version}"
    ver_digest="$sha_digest"
  fi

  ensure_signed "${repo}@${ver_digest}"
  image_digest["$name"]="$ver_digest"
}

declare chart_digest=""

# chart_revision prints the source commit recorded in a published chart. A chart
# that cannot be read is an error, never an empty revision.
chart_revision() {
  local meta
  meta="$(helm show chart "oci://${registry}/charts/weir" --version "$version" "${helm_flags[@]}")" ||
    fail "could not read chart ${registry}/charts/weir:${version}"
  awk -F': *' '/^[[:space:]]+org\.opencontainers\.image\.revision:/ {gsub(/"/, "", $2); print $2}' <<<"$meta"
}

publish_chart() {
  local ref="${registry}/charts/weir"
  local existing work pkg rev

  step "chart ${ref}:${version}"
  existing="$(find_digest "${ref}:${version}")"
  if [[ -n "$existing" ]]; then
    rev="$(chart_revision)"
    if [[ "$rev" == "$GITHUB_SHA" ]]; then
      echo "identical, skipped: ${ref}:${version} (${existing})"
      chart_digest="$existing"
    else
      fail "${ref}:${version} already exists and was not published from commit ${GITHUB_SHA}; refusing to overwrite it"
    fi
  else
    work="$(mktemp -d)"
    cp -a charts/weir "$work/weir"
    if grep -q '^annotations:' "$work/weir/Chart.yaml"; then
      fail "charts/weir/Chart.yaml already has annotations; teach hack/release/publish.sh to merge them"
    fi
    # Only the throwaway copy is edited. The tree keeps its placeholder.
    cat >>"$work/weir/Chart.yaml" <<EOF
annotations:
  org.opencontainers.image.revision: "${GITHUB_SHA}"
  org.opencontainers.image.source: "https://github.com/${GITHUB_REPOSITORY}"
EOF
    pkg="$work/weir-${version}.tgz"
    helm package "$work/weir" --version "$version" --app-version "$version" \
      --destination "$work" >/dev/null || fail "helm package failed for chart ${version}"
    [[ -f "$pkg" ]] || fail "helm package did not write ${pkg}"
    helm push "$pkg" "oci://${registry}/charts" "${helm_flags[@]}" || fail "helm push failed for ${ref}:${version}"
    chart_digest="$(find_digest "${ref}:${version}")"
    [[ -n "$chart_digest" ]] || fail "${ref}:${version} is missing after push"
    rm -rf "$work"
  fi

  ensure_signed "${ref}@${chart_digest}"
}

release_notes() {
  local file="$1"
  {
    echo "## Changes"
    if [[ "$(jq '.commits | length' "$decision")" -gt 0 ]]; then
      jq -r '.commits[] | "- \(.sha) \(.subject)"' "$decision"
    else
      echo "- no commits recorded for this release"
    fi
    echo
    echo "## Images"
    echo "operator: ${registry}/operator:${version}@${image_digest[operator]}"
    echo "api:      ${registry}/api:${version}@${image_digest[api]}"
    echo
    echo "## Chart"
    echo "oci://${registry}/charts/weir --version ${version}   (${chart_digest})"
    echo
    echo "## Verify"
    echo '```'
    echo "cosign verify ${registry}/operator@${image_digest[operator]} \\"
    echo "  --certificate-identity ${identity} \\"
    echo "  --certificate-oidc-issuer ${issuer}"
    echo '```'
  } >"$file"
}

# create_release is the only place a tag is made. It runs after every artifact
# is published and its signature verified, in the same job as the publish.
create_release() {
  local notes tagged
  step "release ${tag}"
  if gh release view "$tag" >/dev/null 2>&1; then
    echo "release ${tag} already exists, skipped"
    return
  fi
  if tagged="$(git rev-parse -q --verify "refs/tags/${tag}^{commit}")"; then
    [[ "$tagged" == "$GITHUB_SHA" ]] || fail "tag ${tag} exists at ${tagged}, not at ${GITHUB_SHA}; refusing to create a release"
  fi
  notes="$(mktemp)"
  release_notes "$notes"
  if [[ -n "${tagged:-}" ]]; then
    gh release create "$tag" --verify-tag --title "$tag" --notes-file "$notes" || fail "could not create release ${tag}"
  else
    gh release create "$tag" --target "$GITHUB_SHA" --title "$tag" --notes-file "$notes" || fail "could not create release ${tag}"
  fi
  rm -f "$notes"
}

if [[ "$registry_host" == "ghcr.io" ]]; then
  : "${GITHUB_TOKEN:?}"
  step "log in to ${registry_host}"
  echo "$GITHUB_TOKEN" | crane auth login "$registry_host" --username "${GITHUB_ACTOR:-github}" --password-stdin
  echo "$GITHUB_TOKEN" | helm registry login "$registry_host" --username "${GITHUB_ACTOR:-github}" --password-stdin
fi

publish_image operator
publish_image api
publish_chart
create_release
echo "released ${version} from ${GITHUB_SHA}"
