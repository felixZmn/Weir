#!/usr/bin/env bash
# Refresh the Go toolchain patch, workflow go-version pins, and CI tool pins.
# Image tags in hack/image-pins.env stay unchanged; those move only in a
# reviewed pull request. Usage: hack/update-pins.sh
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

need() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "missing $1" >&2
    exit 1
  }
}
need python3
need curl

latest_go="$(python3 - <<'PY'
import json, urllib.request
with urllib.request.urlopen("https://go.dev/dl/?mode=json", timeout=30) as r:
    releases = json.load(r)
for rel in releases:
    ver = rel.get("version", "")
    if rel.get("stable") and ver.startswith("go1.27."):
        print(ver[2:])
        break
else:
    raise SystemExit("no stable Go 1.27 release found")
PY
)"

latest_gomod() {
  local module="$1"
  python3 - "$module" <<'PY'
import json, sys, urllib.request
mod = sys.argv[1]
url = "https://proxy.golang.org/" + mod + "/@latest"
with urllib.request.urlopen(url, timeout=30) as r:
    print(json.load(r)["Version"])
PY
}

latest_github() {
  local repo="$1"
  local prefix="${2:-}"
  python3 - "$repo" "$prefix" <<'PY'
import json, sys, urllib.request
repo, prefix = sys.argv[1], sys.argv[2]
req = urllib.request.Request(
    f"https://api.github.com/repos/{repo}/releases?per_page=30",
    headers={"User-Agent": "weir-update-pins", "Accept": "application/vnd.github+json"},
)
with urllib.request.urlopen(req, timeout=30) as r:
    releases = json.load(r)
for rel in releases:
    tag = rel.get("tag_name") or ""
    if rel.get("draft") or rel.get("prerelease"):
        continue
    if prefix and not tag.startswith(prefix):
        continue
    print(tag)
    break
else:
    raise SystemExit(f"no matching release for {repo} prefix {prefix!r}")
PY
}

current_go="$(awk '/^go / { print $2; exit }' go.mod)"
if [[ "$current_go" != "$latest_go" ]]; then
  echo "Go ${current_go} -> ${latest_go}"
  sed -i "s/^go ${current_go}$/go ${latest_go}/" go.mod
  sed -i "s/go-version: \"${current_go}\"/go-version: \"${latest_go}\"/" \
    .github/workflows/delivery.yml .github/workflows/codeql.yml
fi

declare -A next=(
  [SETUP_ENVTEST_VERSION]="$(latest_github kubernetes-sigs/controller-runtime)"
  [CRANE_VERSION]="$(latest_github google/go-containerregistry)"
  [KO_VERSION]="$(latest_github google/ko)"
  [HELM_VERSION]="$(latest_github helm/helm v3.)"
  [GOVULNCHECK_VERSION]="$(latest_gomod golang.org/x/vuln)"
  [GOLANGCI_LINT_VERSION]="$(latest_github golangci/golangci-lint v2.)"
)

tmp="$(mktemp)"
while IFS= read -r line || [[ -n "$line" ]]; do
  if [[ "$line" =~ ^([A-Z0-9_]+)=(.*)$ ]]; then
    key="${BASH_REMATCH[1]}"
    if [[ -n "${next[$key]:-}" && "${next[$key]}" != "${BASH_REMATCH[2]}" ]]; then
      echo "${key} ${BASH_REMATCH[2]} -> ${next[$key]}"
      line="${key}=${next[$key]}"
    fi
  fi
  printf '%s\n' "$line" >> "$tmp"
done < hack/ci-versions.env
mv "$tmp" hack/ci-versions.env
