# Weir

[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-native-326CE5?logo=kubernetes&logoColor=white)](https://kubernetes.io/)
[![Helm](https://img.shields.io/badge/Helm-chart-0F1689?logo=helm&logoColor=white)](charts/weir)

Kubernetes-native multi-user RSS reader. One operator fetches each feed once and stores the articles in Postgres. People sign in with OIDC and keep their own subscriptions, folders, and read state on top of that shared catalog.

The reader is a React app served by the API. NetNewsWire and Reeder can use the same API through a Google Reader compatible sync endpoint.

## Architecture

| Piece | Role |
| --- | --- |
| Operator | Reconciles `Subscription` and `Feed`. Fetches RSS, Atom, and JSON Feed. |
| Postgres | Articles, per-user state, and sync sessions. Provisioned with Crunchy PGO. |
| API | OIDC bearer tokens, library, articles, and the reader page. No general internet egress. |
| Reader | React 19, Vite, and Mantine. Embedded in the API image. |

Feeds are identified by a hash of the normalized URL, so two people subscribing to the same address share one `Feed`. The operator is the only workload that contacts news servers. The API may reach only the database, the Kubernetes API, and the configured identity provider.

Fetching follows the publisher's advertised rhythm, recent quiet stretches, and recent failures. The floor is 15 minutes and the ceiling is 24 hours. One site is checked at a time, with at least 10 seconds between starts, and at most 8 checks in flight. `kubectl get feeds` shows the next check time and that gap.

## Install

You need a Kubernetes cluster with [PGO](https://access.crunchydata.com/documentation/postgres-operator/latest) installed, a storage class (the chart defaults to `longhorn`), and images the cluster can pull. Default repository: `ghcr.io/felixzmn/weir`. Set the operator tag on `image.tag` and the API tag on `api.image.tag`.

```bash
helm upgrade --install weir ./charts/weir \
  --namespace weir --create-namespace \
  --set image.repository=ghcr.io/felixzmn/weir \
  --set image.tag=<operator-tag> \
  --set api.image.tag=<api-tag> \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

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

## Sync clients

After signing in, mint a credential with `POST /v1/sync-credentials`. The secret is shown once. It is an API token, not an account password. Point the client at the API base URL and sign in with your OIDC email plus that secret. Revoke it with `DELETE /v1/sync-credentials/{id}`.


