<!--
Sync Impact Report
- Version change: (none / scaffold) → 1.0.0
- Modified principles: N/A (founding document; template placeholders replaced)
- Added sections:
  - Core Principles I–XIII (non-negotiable constraints + architectural principles)
  - Technology Mandates
  - Simplicity Gates
  - Governance (founding ratification)
- Removed sections: N/A (scaffold had only placeholders)
- Follow-up TODOs: none
-->

# Weir Constitution

## Core Principles

### I. Kubernetes-Only (NON-NEGOTIABLE)

Every runnable artifact MUST run inside a Kubernetes cluster. There is no local
mode, no docker-compose mode, no bare-metal mode, and no single-binary
distribution for end-user operation. Specs, plans, and tasks that introduce a
non-Kubernetes runtime are invalid and MUST be rejected without implementing
them.

**Rationale**: Feed fetching is a continuous reconciliation workload. A
cluster-scoped control loop is the native home for that model; alternate
runtimes fork the product into incompatible operational paths.

### II. Cloud-Native Multi-User From First Commit (NON-NEGOTIABLE)

The system is multi-user and cloud-native from the first commit. MUST NOT adopt
single-user shortcuts, embedded authentication, or application state outside
the database or a PersistentVolumeClaim. Every authenticated query MUST be
scoped by user identity; cross-user data leakage is a correctness bug, not a
hardening backlog item.

**Rationale**: RSS subscriptions and read state are per-user; shared fetch
state is per-feed. Collapsing those models early creates irreversible data
isolation debt.

### III. CRDs Are Control Plane, PostgreSQL Is Data Plane (NON-NEGOTIABLE)

Custom Resources hold only slowly changing control-plane state: feed identity,
schedule, and conditions. Article content, read states, and user data MUST
NEVER be stored in etcd. No CRD object MAY exceed safe etcd size limits.

**Rationale**: etcd is the Kubernetes control store, not an article archive.
High-churn, high-volume content belongs in PostgreSQL; putting it in CRDs
risks etcd exhaustion and API-server instability.

### IV. No Secrets in Git (NON-NEGOTIABLE)

Secrets MUST NEVER be committed to git. All secret material MUST be provisioned
via External Secrets Operator only.

**Rationale**: Multi-tenant RSS deployments carry IdP client secrets, database
credentials, and object-storage keys. Git history is not a secret store.

### V. Reconciliation Over Orchestration

All feed fetching MUST be performed by controllers reconciling Feed CRDs:
level-triggered, idempotent, scheduled with RequeueAfter, with exponential
backoff on failure, and status reported via conditions. MUST NOT implement fetch
loops in the API. MUST NOT use CronJob-per-feed designs.

**Rationale**: Fetching hundreds or thousands of feeds is a classic
reconciliation problem—desired interval vs. last successful fetch—not a
batch orchestration problem. Controllers already provide backoff, status, and
rescheduling semantics.

### VI. Identity by URL Hash

A Feed's name MUST be derived from the hash of its URL so that duplicate
subscriptions across users converge to one Feed object and one fetch.
Deletion MUST use finalizers. A Feed with zero remaining Subscriptions MUST be
garbage-collected.

**Rationale**: Many users subscribe to the same feed. Deduplicating by URL hash
keeps fetch cost proportional to unique feeds, not user count, and makes
lifecycle ownership explicit via Subscription references.

### VII. Process Isolation by Risk

The operator (fetches untrusted internet content) and the API (serves
authenticated users) MUST be separate Deployments with separate RBAC.
NetworkPolicy MUST grant internet egress ONLY to the operator; the API MUST
have none.

**Rationale**: Feed XML/HTML is hostile input from arbitrary hosts. Isolating
fetch risk from the authenticated serving path limits blast radius if parsing
or SSRF defenses fail.

### VIII. Untrusted Input Is Hostile

All feed HTML MUST be sanitized at ingest. Fetchers MUST enforce response size
caps, fetch timeouts, and per-host politeness rate limiting. Parsing MUST NEVER
run with elevated privileges.

**Rationale**: RSS/Atom payloads routinely embed attacker-controlled markup and
can trigger amplification or resource exhaustion. Defense belongs at ingest,
before content reaches users or privileged processes.

### IX. Auth Is Standard OIDC, Nothing Else

The API MUST depend ONLY on standard OIDC: issuer URL, OIDC discovery
(`.well-known/openid-configuration`), JWKS validation, and standard claims
(`sub`, `email`). MUST NOT contain IdP-specific code paths, SDKs, or API calls.
The IdP is a deployment-time value (`auth.issuer`, `auth.clientId`, and a
`secretRef` in chart values). MUST NOT implement local accounts or password
storage.

**Rationale**: Multi-user correctness starts at identity. Standard OIDC keeps
the codebase IdP-agnostic while ensuring every data access is attributable to a
stable subject claim.

### X. Least Privilege Everywhere

Operator RBAC MUST be limited to its own CRDs. Containers MUST run as non-root
from distroless images built with ko. Images MUST be signed with cosign.

**Rationale**: The operator talks to the public internet and to the Kubernetes
API; the API talks to user data. Narrow credentials and signed, minimal images
reduce the cost of compromise in either plane.

### XI. Everything Is GitOps-able

There MUST be one Helm chart including CRDs, installable and upgradable by Flux
or Argo CD with zero manual steps. Schema migrations MUST run as pre-install /
pre-upgrade Jobs.

**Rationale**: Cluster-native delivery is how operators adopt the product.
Manual CRD installs or out-of-band migrations break GitOps convergence and
create version skew between control plane and data plane.

### XII. Observability Is a Feature

The system MUST emit OpenTelemetry traces, Prometheus metrics per feed (fetch
duration, outcomes, error counts), and structured logs. Feed health MUST be
visible via `kubectl get feeds -w`, not only in the UI. Database health MUST
use the Postgres exporter provided by the database operator — MUST NOT build
custom database metrics.

**Rationale**: Feed fetch failures are operational incidents. Conditions on the
Feed CR make health first-class for cluster operators; metrics and traces make
latency and error patterns diagnosable without reading application internals.

### XIII. Test the Contract, Not the Mock

Controllers MUST be tested with envtest against real API-server semantics.
Feed parsing MUST be tested against a real-world RSS/Atom corpus. API
integration tests MUST run against an ephemeral PostgreSQL instance. Auth tests
MUST run against a containerized generic OIDC provider, never a vendor-specific
mock.

**Rationale**: Controller behavior, feed dialects, SQL constraints, and OIDC
discovery edge cases are exactly where mocks lie. Contract tests catch the
failures users hit in production.

## Technology Mandates

These mandates are changeable ONLY via constitutional amendment, not by feature
specs or agent judgment:

- **Language**: Go for both operator and API.
- **Control plane**: Kubebuilder / controller-runtime for CRDs and controllers.
- **Database lifecycle**: Crunchy Postgres for Kubernetes (PGO). The chart
  manages a `PostgresCluster` CR; backups via pgBackRest to S3/GCS/Azure object
  storage; HA via the operator's built-in mechanism. The application MUST NEVER
  manage Postgres itself.
- **Auth**: Any OIDC-compliant issuer via discovery. The codebase MUST contain
  ZERO references to a specific IdP product.
- **Build & delivery**: ko for image builds, Helm for packaging, Flux or Argo CD
  for delivery.
- **Secrets**: External Secrets Operator only (see Principle IV).

## Simplicity Gates

The following MUST NOT be introduced until a written requirement justifies them:

- No message broker (NATS/Kafka) until a spec requires async processing.
- No external search engine until Postgres full-text search measurably fails.
- No GraphQL.
- No feature-flag frameworks.
- No IdP-bundling "batteries included" mode that makes Keycloak or any other
  specific IdP a hard dependency — optional example overlays only.

Complexity MUST be justified by a written requirement, never anticipated.

## Governance

This constitution is the supreme project governance document. When a spec, plan,
task list, or agent judgment conflicts with this constitution, the constitution
wins.

- **Version**: This is constitution v1.0.0, the founding version.
- **Amendments**: Any principle, constraint, technology mandate, or simplicity
  gate change REQUIRES a new `/speckit-constitution` invocation with an explicit
  semantic version bump:
  - MAJOR: backward-incompatible removals or redefinitions of principles or
    non-negotiable constraints.
  - MINOR: new principle/section or materially expanded guidance.
  - PATCH: clarifications, wording, and non-semantic refinements.
- **Compliance**: Reviews of specs, plans, and PRs MUST verify alignment with
  non-negotiable constraints and technology mandates before merge. Invalid
  non-Kubernetes runtimes, etcd-backed article storage, secrets in git, and
  IdP-specific code are automatic rejection criteria.
- **Ratification**: Adopted as the founding constitution for Weir, a
  Kubernetes-native multi-user RSS reader.

**Version**: 1.0.0 | **Ratified**: 2026-11-13 | **Last Amended**: 2026-11-13
