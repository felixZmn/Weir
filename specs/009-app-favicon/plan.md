# Implementation Plan: Application Favicon

**Branch**: `009-app-favicon` | **Date**: 2026-11-27 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/009-app-favicon/spec.md`

## Summary

Give Weir one application icon so a tab, a bookmark, and a home-screen
shortcut show the same mark as the reader. The mark is a small article
on the reader's warm paper: a short ink headline, a short terracotta rule,
and quieter body lines.
It is a static file set shipped with the existing reader build. The API
already serves those files. No feed icon, library control, database row, or
cluster object changes.

## Technical Context

**Language/Version**: The reader stays React 19, Vite, and Mantine. Go
1.27.4 is unchanged; this feature adds no Go code.

**Primary Dependencies**: Vite's existing `public/` copy into
`internal/api/webui/dist`, and the API's existing static file handler.
No new package.

**Storage**: N/A. The mark is files in the reader build. Nothing is stored
per person, per feed, or in the cluster.

**Testing**: A Vitest file check of `web/index.html`, the SVG, the manifest,
and the PNG dimensions. No envtest, no Postgres, no OIDC. A browser check
confirms the tab, a new bookmark, and the shortcut icon.

**Target Platform**: Kubernetes only, as the reader already is. The icon is
part of the API image built with the web embed. Browsers that show a tab
icon, a bookmark icon, or a home-screen shortcut.

**Project Type**: Static reader assets. No new Deployment, route, CRD, or
migration.

**Performance Goals**: The icon is a few kilobytes served with the page.
Opening the reader does not fetch it from anywhere but this site.

**Constraints**: Constitution v1.0.0. Colors are the ones already on the
page: paper `#f6f1e7`, ink `#2c2a26`, body `#5c564e`, accent `#c4654a`.
The headline, the rule, and the lines stay inside a circular crop. The
header word, the library control, and feed pictures stay as they are. The
untagged API placeholder page is not the reader and is left alone.

**Scale/Scope**: One mark for every visitor, on every reader page, before
and after sign-in.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | The icon ships inside the existing API Deployment. No new runtime |
| II. Cloud-native multi-user | PASS | One mark for every visitor. No per-user state |
| III. CRDs control / PG data | PASS | No CRD and no table. The mark is a build artifact |
| IV. No secrets in git | PASS | No secret |
| V. Reconciliation over orchestration | PASS | No fetch loop and no CronJob |
| VI. Identity by URL hash | PASS | Feed identity is untouched |
| VII. Process isolation by risk | PASS | The API still has no internet egress. The icon is a same-origin file |
| VIII. Untrusted input is hostile | PASS | The SVG is authored in-repo, path and fills only, with no script or external reference |
| IX. Standard OIDC | PASS | The icon is shown before sign-in. Auth is unchanged |
| X. Least privilege | PASS | No new RBAC or image base |
| XI. GitOps-able | PASS | No chart change. The next API image carries the files |
| XII. Observability | PASS | No new signal. A missing icon is a page asset, not a feed failure |
| XIII. Test the contract | PASS | Vitest reads the files the browser will receive. No mock of the icon |
| Tech mandates | PASS | No new language, store, or delivery tool |
| Simplicity gates | PASS | No broker, search, GraphQL, or feature flag |

**Post-design re-check**: PASS. The design adds files under `web/public`,
link tags in `web/index.html`, and one Vitest file. It does not add a
handler, a migration, a CRD field, an egress path, or a second logo. No
gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/009-app-favicon/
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
web/index.html                 # icon, apple-touch, and manifest links; title stays Weir
web/public/favicon.svg         # source drawing
web/public/favicon-32.png      # tab fallback
web/public/favicon.ico         # same 32-pixel picture, for the conventional request
web/public/apple-touch-icon.png
web/public/icon-192.png
web/public/icon-512.png
web/public/site.webmanifest
web/src/app-icon.test.ts       # file contract
```

**Structure Decision**: Stay in the reader. Vite already copies `web/public`
to the root of `internal/api/webui/dist`, and the API already serves that
root for any path that is not an API route. The React tree is unchanged.

## Complexity Tracking

No constitution violations.
