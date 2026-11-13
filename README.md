# Weir

Kubernetes-native, multi-user RSS reader. Governance: `.specify/memory/constitution.md`.

## Feature 001 — Feed ingestion engine

Operator reconciles `Subscription` / `Feed` CRDs, fetches feeds, stores items in
PostgreSQL (PGO). Interface: `kubectl` only.

- Spec/plan/tasks: `specs/001-feed-ingestion/`
- Quickstart: `specs/001-feed-ingestion/quickstart.md`
- Chart: `charts/weir/`

```bash
export PATH="/usr/local/go/bin:/usr/local/ko:$PATH"
make test
make build
./hack/ko-build.sh
```
