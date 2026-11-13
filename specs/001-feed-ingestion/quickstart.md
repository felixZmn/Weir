# Quickstart Validation: Feed Ingestion Engine

**Feature**: `001-feed-ingestion` | **Date**: 2026-11-13

End-to-end checks that prove the operator works via `kubectl` only. See
[data-model.md](./data-model.md) and [contracts/](./contracts/) for field
semantics. Implementation steps live in `tasks.md` (after `/speckit-tasks`).

## Prerequisites

- Kubernetes cluster with permissions to install Helm charts and CRDs
- [Crunchy PGO](https://access.crunchydata.com/documentation/postgres-operator/latest/)
  available in the cluster (or installed as a chart dependency/prerequisite)
- PGO will create the DB user Secret automatically; chart consumes its `uri` key
  (no External Secrets Operator required for the database)
- `helm`, `kubectl`, and (for image publish) `ko` + registry access

## Setup

1. Build and publish the operator image with `ko` (exact command in tasks).
2. Install the minimal chart, e.g.:

   ```bash
   helm upgrade --install weir ./charts/weir \
     --namespace weir --create-namespace \
     -f values-for-your-cluster.yaml
   ```

   Values must reference External Secrets / image repo; they must not embed
   raw database passwords in git-tracked files.

3. Wait until the operator Deployment is Ready and PostgresCluster is ready
   (PGO conditions). Migration Job should complete successfully.

## Scenario A — Single subscription fetch (P1)

```bash
kubectl -n weir apply -f - <<'EOF'
apiVersion: weir.rss/v1alpha1
kind: Subscription
metadata:
  name: demo-alice
spec:
  owner: alice
  url: https://example.com/feed.xml
EOF

kubectl -n weir get feeds -w
```

**Expect**:
- Exactly one Feed appears (name = URL-hash form)
- `Ready=True` after first successful fetch
- `itemCount` ≥ 0 and equals rows stored for that feed
- Article bodies absent from `kubectl get feed <name> -o yaml` status

## Scenario B — URL convergence (P1)

Apply a second Subscription with the same URL and `owner: bob`.

**Expect**: Still exactly one Feed; one fetch timeline (`lastFetchTime` not
doubled as two independent schedules).

## Scenario C — Garbage collection (P2)

Delete one Subscription, then the last.

**Expect**: After the last delete, Feed is removed; SQL items for that feed
are gone; no further fetches.

## Scenario D — Failure backoff (P2)

Point a Subscription at a non-routable or malformed feed URL.

**Expect**: `Ready=False`, non-empty message, `errorCount` increments, retry
gaps grow (inspect reconcile requeue / timestamps).

## Scenario E — Conditional GET (P3)

Against a test feed that returns ETag then 304 (fixture server or controlled
origin).

**Expect**: Second reconcile does not grow `itemCount`; Ready remains healthy;
304 is not an error.

## Scenario F — SSRF block (clarification)

Subscription URL resolving to loopback/private address without allow-list.

**Expect**: `Ready=False`, blocked-target reason/message; no successful store.

## Automated checks (after implementation)

```bash
# Controller contract tests (envtest)
go test ./internal/controller/...

# Parser corpus
go test ./test/corpus/...

# Store + ephemeral Postgres
go test ./test/integration/...
```

## Done when

All acceptance scenarios in [spec.md](./spec.md) pass on a real cluster using
only Helm install + `kubectl`, and automated tests above are green.
