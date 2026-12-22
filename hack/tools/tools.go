//go:build tools

package tools

import (
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
	_ "github.com/google/go-containerregistry/cmd/crane"
	_ "github.com/google/ko"
	_ "golang.org/x/vuln/cmd/govulncheck"
	_ "helm.sh/helm/v3/cmd/helm"
	_ "sigs.k8s.io/controller-runtime/tools/setup-envtest"
)
