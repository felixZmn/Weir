# Weir

Kubernetes-native, multi-user RSS reader. Governance: `.specify/memory/constitution.md`.

## Feature 001 — Feed ingestion engine

Operator reconciles `Subscription` / `Feed` CRDs, fetches feeds, stores items in
PostgreSQL (PGO). Interface: `kubectl` only.

- Spec/plan/tasks: `specs/001-feed-ingestion/`
- Quickstart: `specs/001-feed-ingestion/quickstart.md`

## Feature 002 — Identity and multi-user API

Separate API Deployment: OIDC JWT validation (required audience), data-plane
subscriptions/folders/article state in PostgreSQL, shared Feed ensure/GC via
Kubernetes client. NetworkPolicy denies general internet egress (issuer CIDR
allow-list only).

- Spec/plan/tasks: `specs/002-multi-user-api/`
- Quickstart: `specs/002-multi-user-api/quickstart.md`
- OpenAPI: `specs/002-multi-user-api/contracts/openapi.yaml`

```bash
export PATH="/usr/local/go/bin:/usr/local/ko:$PATH"
make test
make build
make api-build
./hack/ko-build.sh   # builds operator + api images
```

Chart values: `auth.issuer`, `auth.audience`, `auth.issuerCIDR(s)`, `api.*`.
When the public IdP VIP hairpins from pods, prefer in-cluster
`auth.discoveryURL` + `auth.rewriteBase` (see `charts/weir/README.md`).

## Feature 003 — Google Reader compatible sync

Same API Deployment exposes classic greader paths for NetNewsWire/Reeder.
Mint a sync credential via `POST /v1/sync-credentials` (OIDC; secret shown once —
an API token, not an account password). ClientLogin uses OIDC email + that
secret. Spec/quickstart: `specs/003-greader-sync-api/`.

## Feature 004 — Responsive RSS reader

The reader page lives in `web/` and is served by the API. Build the page, then
the API image. `make web-build` writes the Vite output. `make ko-build-api`
and `./hack/ko-build.sh` depend on that step and compile with `-tags weirweb`.
A bare `ko build ./cmd/api` embeds the placeholder page instead of the reader.

```bash
make web-build
make ko-build-api
```
