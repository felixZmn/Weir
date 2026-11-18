# Implementation Plan: Google Reader Compatible Sync API

**Branch**: `003-greader-sync-api` | **Date**: 2026-11-18 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/003-greader-sync-api/spec.md` (backfilled 2026-11-18)

## Summary

Google Reader–compatible protocol façade on the existing API Deployment so
NetNewsWire and Reeder (and best-effort FreshRSS-oriented clients) can sync
before any first-party UI. Users mint scoped sync credentials via OIDC-protected
native API (secret once); ClientLogin accepts OIDC email + sync credential
(never account passwords). Auth sessions last 2 weeks; edit tokens are real and
**required** on mutations. Canonical feed stream ids in responses are
`feed/<numeric>`; URL form accepted on input; item `origin.streamId` matches
subscription ids. Subscriptions may store optional title/website. Handlers mount
at API root and under `/api/greader.php`. SC-002 CI path: NNW/Reeder wire
fixtures under `testdata/greader/` + `TestGreaderFixtures*`.

## Technical Context

**Language/Version**: Go 1.23+ (same module as API/operator)

**Primary Dependencies**: Existing `chi` router + `internal/api` handlers/store;
`golang.org/x/crypto` (argon2); controller-runtime Feed bridge; ko; Helm;
OpenTelemetry/Prometheus already on API

**Storage**: PostgreSQL (PGO). Tables: `sync_credentials`, `greader_sessions`,
`greader_edit_tokens`; subscription columns `title`, `website` (migration
`000004`). Reuse `users`, `subscriptions`, `folders`, `items`, `article_states`.
No new CRDs.

**Testing**: `test/api` harness (ephemeral Postgres): sync-credential
mint/revoke; ClientLogin; Auth TTL/revoke; edit-token required; greader ↔
native read/star; subscribe/unsubscribe Feed ensure/GC; per-feed stream
pagination; title/folder edit. Wire fixtures under
`testdata/greader/{netnewswire,reeder}/` + `TestGreaderFixtures*` (FR-011 /
SC-002). Optional lab: live NNW/Reeder against cluster.

**Target Platform**: Kubernetes only (extend existing API Deployment)

**Project Type**: Kubernetes operator + HTTP API + Helm chart (single Go module)

**Performance Goals**: Correct protocol compatibility and single source of
truth over raw throughput. Fail closed on bad/revoked credentials. Per-feed
continuation correct under multi-feed load.

**Constraints**: Constitution v1.0.0; no password store / local accounts; no
IdP product code; API no general internet egress; email+sync-cred ClientLogin;
secret once; multi-cred; 2-week Auth TTL; revoke kills sessions; real edit
tokens; numeric feed ids in responses; acceptance = NetNewsWire + Reeder;
OPML/mark-all/rename-tag/disable-tag out of scope.

**Scale/Scope**: Greader façade + sync-credential native endpoints + schema +
wire fixtures. No web UI. No full greader surface beyond NNW/Reeder + documented
FreshRSS-compatible response shapes.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Same API Deployment; no new runtime |
| II. Cloud-native multi-user | PASS | All greader ops scoped to user from Auth→credential→user |
| III. CRDs control / PG data | PASS | Auth/session + title/website in PG; Feeds unchanged |
| IV. No secrets in git | PASS | Credential secrets hashed at rest; plaintext only in mint response |
| V. Reconciliation over orchestration | PASS | No fetch in API; Feed ensure/GC via existing bridge |
| VI. Identity by URL hash | PASS | Subscribe/unsubscribe reuse urlhash + dual-count GC |
| VII. Process isolation by risk | PASS | Greader on API Deployment; no new internet egress |
| VIII. Untrusted input hostile | PASS | URL validation on subscribe; stream/item ids validated |
| IX. Standard OIDC | PASS | Identity OIDC-only; sync credentials are post-OIDC delegated secrets |
| X. Least Privilege | PASS | No new operator RBAC; API Feed verbs unchanged |
| XI. GitOps-able | PASS | Chart/migrations via migrate Job (`000003` + `000004`) |
| XII. Observability | PASS | Metrics/logs for ClientLogin, greader routes, credential mint/revoke |
| XIII. Test the contract | PASS | Integration tests + NNW/Reeder wire fixtures (`TestGreaderFixtures*`) |
| Tech mandates | PASS | Go, PGO, ko, Helm; zero IdP product refs |
| Simplicity gates | PASS | No broker/GraphQL/UI/IdP bundle; protocol façade only |

**Post-design re-check**: PASS — Native OpenAPI covers sync-credential
lifecycle; greader contract documents numeric feed ids, strict `T`, SID+Auth
ClientLogin, dual mount, `ac=edit`, title/website; data model includes
`000004`; mutations share `article_states` / `subscriptions` with 002; SC-002
fixtures on disk. No unjustified complexity. OPML and related endpoints remain
out of scope.

## Project Structure

### Documentation (this feature)

```text
specs/003-greader-sync-api/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── openapi-sync-credentials.yaml
│   └── greader-protocol.md
├── checklists/requirements.md
└── tasks.md                 # /speckit-tasks / Phase 9 convergence
```

### Source Code (repository root)

```text
cmd/api/                     # mount greader + sync-cred routes
internal/api/
├── auth/                    # OIDC middleware for /v1/*
├── handlers/
│   └── sync_credentials.go  # mint/list/revoke (OIDC)
├── greader/                 # ClientLogin, Auth, edit token, protocol handlers
└── httpserver/              # wire /v1/sync-credentials + greader paths
internal/store/              # sync_credentials, sessions, edit tokens, articles FeedName filter
db/migrations/               # 000003 auth; 000004 subscription title/website
charts/weir/migrations/      # keep in sync; migrate Job lists both
test/api/                    # greader + sync-credential integration tests
testdata/greader/            # SC-002 wire fixtures (netnewswire/, reeder/)
```

**Structure Decision**: `internal/api/greader` subpackage + native sync-credential
handlers. One Deployment serves `/v1` (OIDC), classic greader root paths, and
`/api/greader.php/*`. Canonical response feed ids are numeric; URL form on input.

## Complexity Tracking

> No constitution violations requiring justification. Principle IX is satisfied
> because sync credentials are not local account passwords: mint requires a
> prior OIDC session; only hashes are stored; ClientLogin never accepts IdP
> passwords.
