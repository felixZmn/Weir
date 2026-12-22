#!/usr/bin/env bash
# Install CI tools at the versions required by this module.
# Each tool is installed with go install pkg@version so it builds against its
# own module graph. go install -C would share one graph and break older pins.
# Usage: hack/tools/install.sh [tool...]
# With no arguments, installs every tracked tool.
set -euo pipefail

cd "$(cd "$(dirname "$0")" && pwd)"

declare -A pkgs=(
	[setup-envtest]=sigs.k8s.io/controller-runtime/tools/setup-envtest
	[crane]=github.com/google/go-containerregistry/cmd/crane
	[ko]=github.com/google/ko
	[helm]=helm.sh/helm/v3/cmd/helm
	[govulncheck]=golang.org/x/vuln/cmd/govulncheck
	[golangci-lint]=github.com/golangci/golangci-lint/v2/cmd/golangci-lint
)

declare -A mods=(
	[setup-envtest]=sigs.k8s.io/controller-runtime/tools/setup-envtest
	[crane]=github.com/google/go-containerregistry
	[ko]=github.com/google/ko
	[helm]=helm.sh/helm/v3
	[govulncheck]=golang.org/x/vuln
	[golangci-lint]=github.com/golangci/golangci-lint/v2
)

tools=("$@")
if [[ ${#tools[@]} -eq 0 ]]; then
	tools=("${!pkgs[@]}")
fi

for name in "${tools[@]}"; do
	pkg="${pkgs[$name]:-}"
	mod="${mods[$name]:-}"
	if [[ -z "$pkg" || -z "$mod" ]]; then
		echo "unknown tool: $name" >&2
		exit 1
	fi
	ver="$(go list -m -f '{{.Version}}' "$mod")"
	go install "${pkg}@${ver}"
done
