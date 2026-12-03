#!/usr/bin/env bash
# Publish changed images and, when required, the chart. Called from
# .github/workflows/delivery.yml on main.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

: "${GITHUB_SHA:?}"
: "${GITHUB_TOKEN:?}"
: "${GITHUB_REPOSITORY:?}"

before="${GITHUB_EVENT_BEFORE:-}"
identity="https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main"
issuer="https://token.actions.githubusercontent.com"
export GH_TOKEN="$GITHUB_TOKEN"

echo "$GITHUB_TOKEN" | crane auth login ghcr.io --username "${GITHUB_ACTOR:-github}" --password-stdin
echo "$GITHUB_TOKEN" | helm registry login ghcr.io --username "${GITHUB_ACTOR:-github}" --password-stdin

if [[ -z "$before" || "$before" =~ ^0+$ ]]; then
  mapfile -t paths < <(git diff-tree --no-commit-id --name-only -r "$GITHUB_SHA")
  mapfile -t commits < <(git rev-list -n 1 "$GITHUB_SHA")
else
  mapfile -t paths < <(git diff --name-only "$before" "$GITHUB_SHA")
  mapfile -t commits < <(git rev-list "${before}..${GITHUB_SHA}")
fi

args=()
for path in "${paths[@]+"${paths[@]}"}"; do
  args+=(--path "$path")
done
for commit in "${commits[@]+"${commits[@]}"}"; do
  args+=(--message "$(git log -1 --format=%B "$commit")")
  if ! labels="$(gh api --jq '.[].labels[].name' "repos/${GITHUB_REPOSITORY}/commits/${commit}/pulls")"; then
    echo "could not read pull request labels for ${commit}" >&2
    exit 1
  fi
  while IFS= read -r label; do
    [[ -z "$label" ]] && continue
    args+=(--label "$label")
  done <<< "$labels"
done

current="0.1.0"
has_release=false
prev_op=""
prev_api=""
source_commit=""
if tag="$(gh release list --limit 200 --json tagName,isDraft --jq '.[] | select(.isDraft == false) | .tagName' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)"; then
  if [[ -n "$tag" ]]; then
    current="${tag#v}"
    has_release=true
    body="$(gh release view "$tag" --json body --jq .body)"
    source_commit="$(printf '%s\n' "$body" | awk '/^source: /{print $2}')"
    prev_op="$(printf '%s\n' "$body" | awk -F@ '/^operator: /{print $2}')"
    prev_api="$(printf '%s\n' "$body" | awk -F@ '/^api: /{print $2}')"
    if [[ -z "$source_commit" || -z "$prev_op" || -z "$prev_api" ]]; then
      echo "release ${tag} is missing source, operator, or api" >&2
      exit 1
    fi
  fi
fi

chart_changed=false
if [[ -n "$source_commit" ]]; then
  if git diff --name-only "$source_commit" "$GITHUB_SHA" -- charts/weir | grep -q .; then
    chart_changed=true
  fi
fi

plan() {
  go run ./hack/release/cmd/plan \
    --current "$current" \
    --has-release="$has_release" \
    --chart-changed="$chart_changed" \
    --previous-operator "$prev_op" \
    --previous-api "$prev_api" \
    --operator-digest "${1:-}" \
    --api-digest "${2:-}" \
    "${args[@]}"
}

if ! first="$(plan)"; then
  echo "$first" >&2
  exit 1
fi
echo "$first"
build_op="$(jq -r .buildOperator <<<"$first")"
build_api="$(jq -r .buildApi <<<"$first")"

push_image() {
  local name="$1"
  local tag="ghcr.io/felixzmn/weir:${name}-${GITHUB_SHA}"
  if crane digest "$tag" >/dev/null 2>&1; then
    if cosign verify "$tag" --certificate-identity "$identity" --certificate-oidc-issuer "$issuer" >/dev/null; then
      crane digest "$tag"
      return
    fi
    crane delete "$tag"
    echo "deleted unverified ${tag}" >&2
    exit 1
  fi
  local ref tar pushed
  tar="$(mktemp)"
  # This function runs inside a command substitution, which disables set -e.
  # ko 0.17.1 with an empty repository names the image ":latest" and fails.
  # ko.local loads it into the daemon. crane applies the work tag; ko does not push.
  # This function's stdout is the digest only. Progress and tool chatter go to stderr
  # so digests written into values.yaml stay free of ANSI and other control bytes.
  if [[ "$name" == "operator" ]]; then
    ref="$(KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false | tail -1)" || exit 1
  else
    (cd web && npm ci && npm run build) >&2 || exit 1
    ref="$(KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false | tail -1)" || exit 1
  fi
  if [[ -z "$ref" ]]; then
    echo "ko did not print an image reference" >&2
    exit 1
  fi
  docker save "$ref" -o "$tar" >&2 || exit 1
  pushed="$(crane push "$tar" "$tag" | tail -1)" || exit 1
  rm -f "$tar"
  if [[ -z "$pushed" ]]; then
    echo "crane did not print a digest for ${tag}" >&2
    exit 1
  fi
  cosign sign --yes "$pushed" >&2 || exit 1
  if ! cosign verify "$pushed" --certificate-identity "$identity" --certificate-oidc-issuer "$issuer" >/dev/null; then
    crane delete "$tag" || true
    echo "signature failed for ${tag}" >&2
    exit 1
  fi
  crane digest "$tag"
}

digest_only() {
  local raw="$1"
  local d
  d="$(printf '%s\n' "$raw" | grep -E '^sha256:[0-9a-f]+$' | tail -1)"
  if [[ -z "$d" ]]; then
    echo "expected a sha256 digest on stdout, got: ${raw@Q}" >&2
    return 1
  fi
  printf '%s\n' "$d"
}

op_digest="$prev_op"
api_digest="$prev_api"
if [[ "$build_op" == "true" ]]; then
  op_digest="$(digest_only "$(push_image operator)")" || exit 1
fi
if [[ "$build_api" == "true" ]]; then
  api_digest="$(digest_only "$(push_image api)")" || exit 1
fi

if ! second="$(plan "$op_digest" "$api_digest")"; then
  echo "$second" >&2
  exit 1
fi
echo "$second"
pub_op="$(jq -r .publishOperator <<<"$second")"
pub_api="$(jq -r .publishApi <<<"$second")"
pub_chart="$(jq -r .publishChart <<<"$second")"
next="$(jq -r .next <<<"$second")"

drop_tag() {
  local name="$1"
  crane delete "ghcr.io/felixzmn/weir:${name}-${GITHUB_SHA}" >/dev/null 2>&1 || true
}
if [[ "$build_op" == "true" && "$pub_op" != "true" ]]; then
  drop_tag operator
  op_digest="$prev_op"
fi
if [[ "$build_api" == "true" && "$pub_api" != "true" ]]; then
  drop_tag api
  api_digest="$prev_api"
fi

if [[ "$pub_chart" != "true" ]]; then
  echo "nothing to publish"
  exit 0
fi

offer_op="$prev_op"
offer_api="$prev_api"
if [[ "$pub_op" == "true" ]]; then
  offer_op="$op_digest"
fi
if [[ "$pub_api" == "true" ]]; then
  offer_api="$api_digest"
fi

chart_ref="ghcr.io/felixzmn/weir/charts/weir:${next}"
if helm show chart "oci://ghcr.io/felixzmn/weir/charts/weir" --version "$next" >/dev/null 2>&1; then
  chart_digest="$(crane digest "$chart_ref")"
  if ! cosign verify "ghcr.io/felixzmn/weir/charts/weir@${chart_digest}" --certificate-identity "$identity" --certificate-oidc-issuer "$issuer" >/dev/null; then
    echo "chart ${next} exists but the signature does not verify" >&2
    exit 1
  fi
else
  work="$(mktemp -d)"
  cp -a charts/weir "$work/weir"
  python3 - "$work/weir" "$next" "$offer_op" "$offer_api" <<'PY'
import pathlib, sys
chart, version, operator, api = sys.argv[1:]
root = pathlib.Path(chart)
chart_yaml = root / "Chart.yaml"
lines = []
for line in chart_yaml.read_text().splitlines():
    if line.startswith("version:"):
        line = f"version: {version}"
    elif line.startswith("appVersion:"):
        line = f'appVersion: "{version}"'
    lines.append(line)
chart_yaml.write_text("\n".join(lines) + "\n")
section = []
out = []
for line in (root / "values.yaml").read_text().splitlines(True):
    stripped = line.lstrip()
    if line.startswith("image:"):
        section = ["image"]
    elif line.startswith("api:"):
        section = ["api"]
    elif line.startswith("  image:"):
        section = section[:1] + ["image"]
    elif stripped and not line.startswith(" ") and not line.startswith("#") and not line.startswith("image:"):
        section = []
    if section == ["image"] and line.startswith("  digest:"):
        line = f'  digest: "{operator}"\n'
    if section == ["api", "image"] and line.startswith("    digest:"):
        line = f'    digest: "{api}"\n'
    out.append(line)
(root / "values.yaml").write_text("".join(out))
PY
  pkg="$(helm package "$work/weir" --version "$next" --app-version "$next" --destination "$work" | awk '{print $NF}')"
  push_out="$(helm push "$pkg" oci://ghcr.io/felixzmn/weir/charts 2>&1 | tee /dev/stderr)"
  chart_digest="$(printf '%s\n' "$push_out" | awk '/^Digest:/{print $2}' | tail -1)"
  if [[ -z "$chart_digest" ]]; then
    echo "helm push did not report a digest" >&2
    exit 1
  fi
  cosign sign --yes "ghcr.io/felixzmn/weir/charts/weir@${chart_digest}"
  if ! cosign verify "ghcr.io/felixzmn/weir/charts/weir@${chart_digest}" --certificate-identity "$identity" --certificate-oidc-issuer "$issuer" >/dev/null; then
    echo "chart signature failed" >&2
    exit 1
  fi
fi

notes="$(printf 'source: %s\noperator: ghcr.io/felixzmn/weir@%s\napi: ghcr.io/felixzmn/weir@%s\nchart: ghcr.io/felixzmn/weir/charts/weir@%s\n' "$GITHUB_SHA" "$offer_op" "$offer_api" "$chart_digest")"
if gh release view "v${next}" >/dev/null 2>&1; then
  exit 0
fi
gh release create "v${next}" --target "$GITHUB_SHA" --title "v${next}" --notes "$notes"
