# Implementation Plan: Identity Provider Portrait in the Account Menu

**Branch**: `010-idp-user-avatar` | **Date**: 2026-11-29 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/010-idp-user-avatar/spec.md`

## Summary

Show the portrait the identity provider publishes for the signed-in account in
the reader's account button, replacing the generic person symbol. The portrait
is the standard `picture` claim already present in the browser's signed-in
profile; no API, database, or chart change is needed. The image is shown in a
24-pixel circular crop with a warm backing, and the existing person symbol
remains the fallback when the claim is absent, the image cannot be loaded, or
the portrait is still loading. A change of account or picture resets the
portrait state so a previous account's picture is never shown.

## Technical Context

**Language/Version**: React 19 and TypeScript 5.9 in the existing reader.
Go 1.27.4 is unchanged; this feature adds no Go code.

**Primary Dependencies**: `react-oidc-context` / `oidc-client-ts` already expose
the signed-in profile, including the standard `picture` claim, because the
reader already requests the `profile` scope. Phosphor's existing `UserIcon` is
the fallback. No new package.

**Storage**: N/A. The portrait is not stored by Weir. The OIDC user (including
the profile) is already kept in the browser's localStorage by the existing
`oidc-client-ts` user store; this feature adds no key and no database row.

**Testing**: Vitest for the portrait URL rule and the account button states;
Playwright for the real browser flow, at least 10 consecutive account
switches, the fallback, the menu entries, the header layout, and the page
policy. No Go test, envtest, or database test is required.

**Target Platform**: Kubernetes only, as the reader already is. The browser
loads the portrait directly from the provider; the API does not fetch it.

**Project Type**: Reader UI change. No new Deployment, route, CRD, migration,
or sync-protocol field.

**Performance Goals**: The portrait is already in the signed-in profile, so no
additional API request is made. The account menu is usable before the image
loads. The header stays 48 pixels high and the account button stays 32 pixels
square at every breakpoint.

**Constraints**: Constitution v1.0.0. Standard OIDC only: the portrait is the
standard `picture` claim from the existing `profile` scope, with no
IdP-specific endpoint or SDK. The image policy already allows remote and data
images, so the CSP is unchanged. The image is untrusted display content: only
http, https, and `data:image/` locations are used; other schemes fall back.
The account button keeps its `aria-label="Account"`; the portrait is
decorative. The portrait is read from the ID token profile already used for
the account name; a provider that returns `picture` only from UserInfo is
treated as having no portrait and shows the fallback. No upload, no copy, no
proxy, no cache-busting parameter (signed image locations must remain valid).
A session refresh is a new sign-in or a reload that restores the stored
profile. Silent renew stays off.

**Scale/Scope**: One portrait per signed-in session. The feature applies to
every account in the web reader; it does not change feeds, articles, folders,
OPML, GReader sync, or any other client.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | The portrait is a reader display in the existing API Deployment. No new runtime |
| II. Cloud-native multi-user | PASS | The portrait belongs to the signed-in session. No storage and no cross-user lookup |
| III. CRDs control / PG data | PASS | No CRD and no table. The portrait is not stored |
| IV. No secrets in git | PASS | No secret |
| V. Reconciliation over orchestration | PASS | No fetch loop and no CronJob |
| VI. Identity by URL hash | PASS | Feed identity is untouched |
| VII. Process isolation by risk | PASS | The browser loads the provider image directly. The API does not fetch it and keeps no egress |
| VIII. Untrusted input is hostile | PASS | Only http, https, and `data:image/` locations; `<img>` sandbox; no HTML sink; fallback on error; no referrer |
| IX. Standard OIDC | PASS | The portrait is the standard `picture` claim from the existing `profile` scope. No IdP-specific endpoint, SDK, or code |
| X. Least privilege | PASS | No new RBAC, image base, or secret |
| XI. GitOps-able | PASS | No chart change. The next API image carries the reader change |
| XII. Observability | PASS | No new signal. A missing portrait is a display fallback, not a feed failure |
| XIII. Test the contract | PASS | Vitest for the URL rule and states; Playwright for the real browser flow, account switches, layout, and policy. No mock of the provider image beyond a profile fixture |
| Tech mandates | PASS | React/Vite already; no new language, store, or delivery tool |
| Simplicity gates | PASS | No broker, search, GraphQL, feature flag, or new package |

**Post-design re-check**: PASS. The design adds one small reader component, one
CSS block, and tests. It does not add an API field, a database column, a CRD
field, an egress path, or a new dependency. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/010-idp-user-avatar/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── ui.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
web/src/reader/account-menu.tsx        # render the portrait inside the account button
web/src/reader/account-portrait.tsx    # URL rule, portrait/fallback states
web/src/reader/account-portrait.test.tsx
web/src/reader/account-menu.test.tsx
web/src/reader/shell.css               # 24-pixel circular crop and warm backing
web/e2e/session-setup.ts               # profile override for a picture and username
web/e2e/account-avatar.spec.ts         # portrait, fallback, switch, layout, policy
```

**Structure Decision**: Stay in the reader. The signed-in profile is already
in the browser, so the portrait is a display change only. The API, database,
chart, CRDs, OPML, and GReader paths are unchanged. The existing
`img-src 'self' data: blob: http: https:` page policy already covers the
provider image.

## Complexity Tracking

No constitution violations.
