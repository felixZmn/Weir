# Weir

[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-native-326CE5?logo=kubernetes&logoColor=white)](https://kubernetes.io/)
[![Helm](https://img.shields.io/badge/Helm-chart-0F1689?logo=helm&logoColor=white)](charts/weir)

Kubernetes-native multi-user RSS reader. One operator fetches each feed once and stores the articles in Postgres. People sign in with OIDC and keep their own subscriptions, folders, and read state on top of that shared catalog.

The reader is a React app served by the API. NetNewsWire and Reeder can use the same API through a Google Reader compatible sync endpoint.

## Architecture

| Piece | Role |
| --- | --- |
| Operator | Reconciles `Feed`. Fetches RSS, Atom, and JSON Feed. |
| Postgres | Articles, per-user state, and sync sessions. Provisioned with Crunchy PGO. |
| API | OIDC bearer tokens, library, articles, and the reader page. No general internet egress. |
| Reader | React 19, Vite, and Mantine. Embedded in the API image. |

Feeds are identified by a hash of the normalized URL, so two people subscribing to the same address share one `Feed`. The operator is the only workload that contacts news servers. The API may reach only the database, the Kubernetes API, and the configured identity provider.

Fetching follows the publisher's advertised rhythm, recent quiet stretches, and recent failures. The floor is 15 minutes and the ceiling is 24 hours. One site is checked at a time, with at least 10 seconds between starts, and at most 8 checks in flight. `kubectl get feeds` shows the next check time and that gap.

## Install

You need a Kubernetes cluster with [PGO](https://access.crunchydata.com/documentation/postgres-operator/latest) installed, a storage class (the chart defaults to `longhorn`), and images the cluster can pull. A published chart defaults to the operator and API images with the same version as the chart. Install a version from the registry:

```bash
helm upgrade --install weir oci://ghcr.io/felixzmn/weir/charts/weir \
  --version <version> \
  --namespace weir --create-namespace \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

Do not set `image.tag` or `api.image.tag` for that chart. The images are `ghcr.io/felixzmn/weir/operator` and `ghcr.io/felixzmn/weir/api`, and they are private, so the cluster needs a pull secret (the chart uses `regcred` by default). A checkout of `charts/weir` has the placeholder version `0.0.0-dev`, so set `image.tag` and `api.image.tag` to select a locally built image.

`auth.issuer` must match the token `iss`, and `auth.audience` must match `aud`. The API loads discovery and JWKS from that issuer over the public HTTPS path when the pods can reach it. When NetworkPolicy is enabled, set `auth.issuerEgress` to the gateway that fronts the issuer, including the ports that remain after DNAT. When pods cannot reach the public identity-provider address, set `auth.discoveryURL` and `auth.rewriteBase` to the in-cluster Service. Chart details, NetworkPolicy, and database secrets: [charts/weir/README.md](charts/weir/README.md).

Do not put database passwords or connection strings in git.

## Build

```bash
make test
make web-build      # Vite output under internal/api/webui/dist
make ko-build       # operator image
make ko-build-api   # API image, including the reader
```

`make ko-build-api` and `./hack/ko-build.sh` compile the API with `-tags weirweb`. A bare `ko build ./cmd/api` embeds the placeholder page instead of the reader.

## Release

Releases are automatic. A push to `main` publishes version `X.Y.Z` when it changes a shipping path. The same `X.Y.Z` names the operator image, the API image, the Helm chart, the git tag `vX.Y.Z`, and the GitHub Release. Nobody runs `git tag`, `helm package`, or a registry login.

| Artifact | Location |
|----------|----------|
| Operator image | `ghcr.io/felixzmn/weir/operator:X.Y.Z` |
| API and reader image | `ghcr.io/felixzmn/weir/api:X.Y.Z` |
| Chart | `oci://ghcr.io/felixzmn/weir/charts/weir`, version `X.Y.Z`, default image tags `X.Y.Z` |

The images also carry an immutable `sha-<12 hex of the commit>` tag. Everything is private and signed. The tag and the GitHub Release are created last, only after both images and the chart are published and their signatures verify, so the latest `vX.Y.Z` always names a complete release.

**What publishes.** Any path outside `specs/`, `.specify/`, `.cursor/`, `.claude/`, `.opencode/`, `.github/`, `hack/`, `test/`, `tests/`, `testdata/`, `*.md`, and `*_test.go` ships. A merge that changes only the paths above publishes nothing. Pull requests build and test but never publish. A commit with `[skip release]` in its message does not count toward a release.

**What version.** The version comes from conventional commits since the last `vX.Y.Z` tag, and the highest bump wins. `feat` is a minor release. `type!:` or a `BREAKING CHANGE:` footer is a major release, so the first breaking change from `0.y.z` is `1.0.0`. Every other change, including free-form messages and Dependabot or Renovate updates, is a patch release. The commit type never skips a release, only the paths and `[skip release]` do. With squash merges the pull request title is the commit header, so write it in this style. The old `release:*` labels and `Release-As:` trailers no longer do anything.

**Nothing is committed back.** `charts/weir/Chart.yaml` holds the placeholder `0.0.0-dev`. The published chart gets its version, `appVersion`, and default image tags stamped at package time, and the git tag is the only version record.

**Retries.** Rerunning a release for the same commit skips what already exists. If an image or chart for that version exists but came from a different commit, the run fails and changes nothing. To recover, start the `delivery` workflow by hand on `main` and force a higher bump (`minor` or `major`).

**Manual release.** Start the `delivery` workflow on `main` and pick `auto`, `major`, `minor`, or `patch`. `auto` follows the rules above. A forced level releases even when no shipping path changed.

Install by chart version alone, and verify before install with cosign against the `delivery.yml` workflow on `main`:

```bash
cosign verify ghcr.io/felixzmn/weir/operator:X.Y.Z \
  --certificate-identity https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Dependabot opens one pull request for the minor and patch updates in each of Go modules (the application and `hack/tools`), npm, and GitHub Actions. A major update gets its own pull request. Security fixes stay separate. A Dependabot pull request that passes verification is squash-merged, and the merge starts a release run. A Go or npm merge releases a patch, even when the dependency itself moved a major version. An Actions-only merge or a `hack/tools`-only merge publishes nothing. The Go toolchain version lives in `go.mod`; the workflows read it with `go-version-file`. CI tools (`ko`, `crane`, Helm, `setup-envtest`, `govulncheck`, `golangci-lint`) are requirements of `hack/tools`, and Dependabot proposes their updates. Chart and test image tags are inventoried in `hack/image-pins.env` and change only in a reviewed pull request, including the Postgres helper and the mock OIDC image. Vulnerability checks run in delivery with `govulncheck`. This repository does not upgrade a live cluster.

## Sync clients

After signing in, mint a credential with `POST /v1/sync-credentials`. The secret is shown once. It is an API token, not an account password. Point the client at the API base URL and sign in with your OIDC email plus that secret. Revoke it with `DELETE /v1/sync-credentials/{id}`.


