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

You need a Kubernetes cluster with [PGO](https://access.crunchydata.com/documentation/postgres-operator/latest) installed, a storage class (the chart defaults to `longhorn`), and images the cluster can pull. Published charts already pin the operator and API image digests. Install a version from the registry:

```bash
helm upgrade --install weir oci://ghcr.io/felixzmn/weir/charts/weir \
  --version <version> \
  --namespace weir --create-namespace \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

Do not set `image.tag` or `api.image.tag` for that chart. A checkout of `charts/weir` still renders `repository:tag` when `digest` is empty, which is how a locally built image is selected.

`auth.issuer` must match the token `iss`, and `auth.audience` must match `aud`. When pods cannot reach the public identity-provider address, set `auth.discoveryURL` and `auth.rewriteBase` to the in-cluster Service. Chart details, NetworkPolicy, and database secrets: [charts/weir/README.md](charts/weir/README.md).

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

A change on `main` is verified, then published only when an image or the chart actually changed. Documentation, specifications, and workflow-only edits publish nothing.

The chart version and application version move together. An ordinary change increments the patch number. Label the pull request `release:incompatible`, or add a commit trailer `Release-As: incompatible`, to increment the minor number. Use `release:breaking` or `Release-As: breaking` to increment the major number. The first breaking release from `0.y.z` is `1.0.0`.

GitHub Release `vX.Y.Z` records the source commit and the operator and API digests. Install that chart version from `oci://ghcr.io/felixzmn/weir/charts/weir` and do not set image tags. Before install, verify a digest with cosign against the `delivery.yml` workflow on `main`.

Dependabot opens one pull request for the minor and patch updates in each of Go modules, npm, and GitHub Actions. A major update gets its own pull request. Security fixes stay separate. A Dependabot pull request that passes verification is squash-merged. A Go or npm merge then publishes under the same rules as any other change on `main`, as an ordinary patch. An Actions-only merge publishes nothing. This repository does not upgrade a live cluster.

## Sync clients

After signing in, mint a credential with `POST /v1/sync-credentials`. The secret is shown once. It is an API token, not an account password. Point the client at the API base URL and sign in with your OIDC email plus that secret. Revoke it with `DELETE /v1/sync-credentials/{id}`.


