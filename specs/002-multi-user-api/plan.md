# Implementation Plan: Identity and Multi-User API

**Branch**: `002-multi-user-api` | **Date**: 2026-11-18 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/002-multi-user-api/spec.md`

## Summary

Ship a separate API Deployment that authenticates humans via standard OIDC
(issuer discovery, JWKS, required audience, `sub`-keyed auto-provision), and
exposes a multi-user REST surface for subscriptions, folders, articles, and
per-user read/star state. Per-user subscriptions live in PostgreSQL (data
plane); the API ensures shared Feed CRs and drives last-subscriber GC.
Operator continues to fetch. NetworkPolicy allows API egress only to the
configured issuer host plus in-cluster dependencies—not general internet.

## Technical Context

**Language/Version**: Go 1.23+ (same module as operator; constitution: Go for API)

**Primary Dependencies**: `net/http` + lightweight router (chi); generic OIDC
JWT verification (`coreos/go-oidc` or equivalent—no IdP product SDK);
`jackc/pgx`; existing `internal/urlhash`; controller-runtime / client-go for
Feed ensure/delete; golang-migrate (shared migration Job); ko; Helm 3;
OpenTelemetry + Prometheus client; PGO for Postgres

**Storage**: PostgreSQL (PGO). New tables: `users`, `subscriptions`,
`folders`, `article_states`. Shared `items` from 001 remain the article store.
Feed CRs remain control plane; no per-user state on Feed status.

**Testing**: API integration against ephemeral Postgres + containerized generic
OIDC issuer; unit tests for auth middleware and isolation scoping; concurrent
subscribe race tests; NetworkPolicy/manifest assertions for issuer-only egress.
No vendor-specific IdP mocks in application or test helpers that encode IdP
product APIs.

**Target Platform**: Kubernetes cluster only (API + operator Deployments)

**Project Type**: Kubernetes operator + HTTP API + Helm chart (single Go module)

**Performance Goals**: Correct isolation and idempotent Feed ensure over raw
throughput. Auth failure → 401 with no 500s. Concurrent same-URL subscribe →
exactly one Feed. Default article list newest-first with optional filters.

**Constraints**: Constitution v1.0.0; clarify session: issuer-only API egress;
data-plane subscriptions; cross-user 404; required `aud`; default article list
= all. Zero IdP product names in application code. No GraphQL, no local
passwords, no general API internet egress.

**Scale/Scope**: Multi-user API + chart wiring + schema + Feed lifecycle bridge.
No web UI. Subscription CR path from 001 may remain for kubectl demos; human
product path is API → data plane.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | API + operator Deployments via Helm; no local/compose mode |
| II. Cloud-native multi-user | PASS | OIDC `sub` scoping on every query; no embedded auth |
| III. CRDs control / PG data | PASS | Users, subscriptions, folders, article_states, items in PG; Feeds in etcd |
| IV. No secrets in git | PASS | OIDC/DB material via Secret refs / PGO; nothing raw in git |
| V. Reconciliation over orchestration | PASS | Fetch stays on Feed reconciler; API does not fetch feeds |
| VI. Identity by URL hash | PASS | Same `urlhash` Feed names; ensure/GC from data-plane subscriber count |
| VII. Process isolation by risk | PASS | Separate API Deployment; egress = issuer host + in-cluster only (clarify) |
| VIII. Untrusted input hostile | PASS | URL validation on subscribe; no fetch/parse in API |
| IX. Standard OIDC | PASS | Discovery/JWKS/standard claims only; required audience; no IdP SDK |
| X. Least privilege | PASS | API RBAC limited to Feed ensure/delete (+ read as needed); non-root ko |
| XI. GitOps-able | PASS | Chart adds API Deployment, Service, NetworkPolicy, auth values, migrations |
| XII. Observability | PASS | API metrics/traces/structured logs; Feed health still via kubectl |
| XIII. Test the contract | PASS | Ephemeral PG + generic OIDC container; negative isolation tests |
| Tech mandates | PASS | Go, PGO, ko, Helm; zero IdP product refs in app code |
| Simplicity gates | PASS | No broker/GraphQL/feature-flags/IdP bundle |

**Post-design re-check**: PASS — OpenAPI contract is the user-facing API;
data model keeps all per-user and article state in SQL; Feed ensure/GC bridged
from data-plane counts without storing user rows on CRs; NetworkPolicy model
matches clarify (issuer-only, not unrestricted). No unjustified complexity.

## Project Structure

### Documentation (this feature)

```text
specs/002-multi-user-api/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── openapi.yaml
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
cmd/
├── main.go                  # operator (existing)
└── api/main.go              # API server entrypoint (new)
internal/
├── api/                     # HTTP router, handlers, middleware
│   ├── auth/                # OIDC JWT verify, principal extraction
│   ├── httpserver/          # server wiring
│   └── handlers/            # me, subscriptions, folders, articles
├── controller/              # Feed GC counts data-plane subs (+ CR path)
├── store/                   # extend: users, subscriptions, folders, article_states
├── urlhash/                 # reuse
└── ...                      # fetch/parse unchanged (operator only)
charts/weir/
├── templates/
│   ├── deployment-api.yaml
│   ├── service-api.yaml
│   ├── networkpolicy-api.yaml
│   ├── rbac-api.yaml
│   └── ...                  # existing operator/PGO/migrate
└── values.yaml              # auth.issuer, auth.audience, auth.clientId, secretRefs
db/migrations/               # 000002+ users/subscriptions/folders/article_states
test/
└── api/                     # integration: ephemeral PG + generic OIDC container
```

**Structure Decision**: Extend the existing single-module Kubebuilder layout with
`cmd/api` and `internal/api`, sharing `store` and `urlhash` with the operator.
One Helm chart deploys both workloads with distinct NetworkPolicies and RBAC.

## Complexity Tracking

> No constitution violations requiring justification. Principle VII’s “API has
> no internet egress” is interpreted per clarify Session 2026-11-18 as **no
> general internet egress**, with an explicit allow-list to the configured
> OIDC issuer host for discovery/JWKS.
