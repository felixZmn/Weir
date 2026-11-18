# Research: Identity and Multi-User API

**Feature**: `002-multi-user-api` | **Date**: 2026-11-18

All Technical Context items are constitution-mandated or fixed by the clarify
session. This document records concrete library and design choices.

## 1. OIDC verification library

**Decision**: Validate bearer access tokens with a generic OIDC library
(`github.com/coreos/go-oidc/v3` + `golang.org/x/oauth2` types as needed)
configured with `issuer`, required `audience` (client id / API audience), and
JWKS via discovery. Application code MUST NOT import or name any IdP product.

**Rationale**: Constitution IX; FR-001/002/005; required `aud` from clarify.

**Alternatives considered**:
- Vendor IdP SDKs — forbidden.
- Hand-rolled JWT + JWKS fetch — higher foot-gun risk for rotation/discovery.
- Opaque token introspection — needs extra IdP round-trips and often
  product-specific endpoints; JWT + JWKS fits “standard OIDC only”.

## 2. API as resource server (not interactive IdP client)

**Decision**: Clients perform the interactive OIDC login with the IdP. The API
only validates JWTs. Chart requires `auth.issuer`, `auth.audience` (and may
expose `auth.clientId` as the audience value). A client-secret `secretRef` is
optional and unused for pure JWT validation; omit unless a future confidential
flow needs it.

**Rationale**: Spec assumptions; FR-002 “secret as required by chosen profile”;
resource-server profile does not need a client secret.

**Alternatives considered**:
- API hosts authorization-code redirect — out of scope (no UI); duplicates
  client responsibilities.
- Always require client secret — unused secret surface with no benefit for JWT
  validation.

## 3. HTTP stack

**Decision**: Standard library `net/http` with `go-chi/chi` for routing and
middleware composition.

**Rationale**: Small, idiomatic, enough for REST + auth middleware without
framework lock-in. Aligns with simplicity gates.

**Alternatives considered**:
- Gin/Echo — heavier; less stdlib-shaped.
- gRPC — not requested; clients expect HTTP JSON for this feature.
- GraphQL — constitution simplicity gate.

## 4. Data-plane subscriptions and Feed lifecycle

**Decision**:
1. Persist per-user subscriptions in PostgreSQL (`subscriptions` table).
2. On create: insert row (idempotent on `(user_id, normalized_url)`); ensure
   Feed CR via shared `urlhash` name (create-if-not-exists).
3. On delete: remove row; if no remaining data-plane subscriptions (and no
   remaining Subscription CRs for that normalized URL, for 001 kubectl path
   compatibility), delete the Feed CR; Feed finalizer deletes `items`.
4. Update Feed reconciler subscriber counting to treat **data-plane
   subscriptions ∪ Subscription CRs** as “has subscribers” so neither path
   orphans or double-GCs incorrectly.

**Rationale**: Clarify Q2; FR-007/011; constitution III/VI; preserves 001
kubectl demos without making CR the human source of truth.

**Alternatives considered**:
- Shadow Subscription CR per API subscribe — puts user-facing ownership back
  in etcd; contradicts clarify/data-plane decision.
- API-only Feed delete without reconciler PG awareness — race if API crashes
  mid-GC; reconciler dual-count is safer.
- Remove Subscription CR entirely in 002 — larger break for 001 quickstart;
  defer full CR deprecation.

## 5. Concurrent same-URL ensure

**Decision**: Rely on deterministic Feed names (`urlhash`) + Kubernetes
create-or-get (AlreadyExists → Get). Data-plane uniqueness via
`UNIQUE (user_id, normalized_url)`. Optional short DB transaction around
insert + ensure call ordering: insert first, then ensure Feed; GC only when
count hits zero after delete.

**Rationale**: SC-004; same identity rules as 001.

**Alternatives considered**: Distributed locks / leases — unnecessary with
deterministic names; advisory locks — optional later if stress tests flake.

## 6. Cross-user denial semantics

**Decision**: All get/mutate by id that resolve to another user’s row → HTTP
**404** with no distinguishing body. Lists always `WHERE user_id = $caller`
(empty array, never 403).

**Rationale**: Clarify Q3; FR-012; privacy (no foreign-id confirmation).

**Alternatives considered**: 403 — confirms existence; 403-on-mutate/404-on-read
— inconsistent client handling.

## 7. Article list defaults and filters

**Decision**: `GET /articles` default = all items from caller’s current
subscriptions, ordered by `published_at DESC NULLS LAST`, then `id DESC`.
Query params: `unread=true`, `starred=true` (combinable). Pagination via
`limit` (default 50, max 100) + `cursor` (opaque) for stable pages.

**Rationale**: Clarify Q5; FR-008; SC-006. Pagination numbers are plan defaults
for implementability (not contradicted by spec).

**Alternatives considered**: Unread-default — rejected in clarify; offset
pagination — less stable under concurrent inserts.

## 8. Auto-provisioning

**Decision**: On first authenticated request with valid token, upsert `users`
keyed by `oidc_sub` (= JWT `sub`). Optionally store `email` when present.
Never provision on missing `sub`.

**Rationale**: FR-004/005; User Story 1.

**Alternatives considered**: Explicit registration endpoint — extra step,
conflicts with “auto-provision on first login”.

## 9. NetworkPolicy for API

**Decision**: Dedicated NetworkPolicy for API pods: egress DNS; TCP to
Postgres; TCP to Kubernetes API; HTTPS (or configured port) **only** to the
configured issuer host (CIDR/FQDN policy as supported by cluster CNI—document
values `auth.issuerHost` / egress rules). Ingress: cluster or chart-defined
clients to API Service port. No general `0.0.0.0/0` egress.

**Rationale**: Clarify Q1; FR-013; constitution VII as clarified.

**Alternatives considered**:
- Bundle JWKS at deploy time with zero egress — stale keys on rotation; rejected.
- Unrestricted egress — forbidden.

## 10. Generic OIDC test provider

**Decision**: Integration tests start a **generic** OIDC-compatible container
(e.g. Dex or a mock OAuth2/OIDC server image) configured in test harness only.
Application under test still talks only discovery + JWKS. Assert zero IdP
product imports in `internal/` via lint/grep in CI if practical.

**Rationale**: FR-014; constitution XIII. Test harness naming an image is not
application IdP coupling.

**Alternatives considered**:
- Hand-signed JWTs without discovery — skips JWKS/discovery contract.
- Vendor cloud IdP in CI — product coupling and flaky external deps.

## 11. Auth config surface (Helm)

**Decision**: Values:
- `auth.issuer` (URL)
- `auth.audience` (required; expected `aud`)
- `auth.clientId` (optional alias/documentation; may equal audience)
- `api.image` / resources / Service
- NetworkPolicy issuer egress derived from issuer URL host

Secrets: reuse PGO `uri` for DB; no OIDC client secret required for MVP JWT
validation.

**Rationale**: FR-002; GitOps-friendly; matches 001 Secret patterns.

## 12. Observability

**Decision**: API emits structured logs (request id, `sub` hash or user id,
route, status); Prometheus metrics (request count/latency by route/status;
auth failure count); OpenTelemetry traces on handler spans. Do not put PII
(email) in metric labels.

**Rationale**: Constitution XII.

**Alternatives considered**: Logs-only — insufficient for SC/ops parity with
operator.
