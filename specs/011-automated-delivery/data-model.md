# Data Model: Automated Delivery

No database table and no CRD. These are the records the workflow writes and reads.

## Chart version

The consumer-facing version of one publication. `version` and `appVersion` are the same semver string.

| Field | Rule |
|-------|------|
| Current | Newest GitHub Release tag `vMAJOR.MINOR.PATCH`, without the `v`. If no release exists, `charts/weir/Chart.yaml` `version` (`0.1.0`) is the baseline and is not published |
| Mark | `breaking`, `incompatible`, or unmarked. The most severe mark in the push wins: breaking, then incompatible, then unmarked |
| Next, unmarked | Increment patch |
| Next, incompatible | Increment minor and set patch to 0 |
| Next, breaking | Increment major and set minor and patch to 0. From `0.y.z` this is `1.0.0` |
| Immutability | A version that already exists as a chart tag or as a Release is not pushed again |

Examples: `0.1.0` unmarked → `0.1.1`. `0.1.4` incompatible → `0.2.0`. `0.4.2` breaking → `1.0.0`. `1.2.3` breaking → `2.0.0`. `1.2.3` incompatible → `1.3.0`.

## Published image

One signed manifest for one shipped component.

| Field | Rule |
|-------|------|
| Component | `operator` (feed fetcher, `./cmd`) or `api` (reader, `./cmd/api` with the embedded web build) |
| Repository | `ghcr.io/felixzmn/weir` |
| Digest | `sha256:` digest. This is the identity the chart stores |
| Work tag | `operator-<full git commit>` or `api-<full git commit>`. Used to find the manifest on retry. Not a floating channel |
| Signature | Cosign signature over the digest. Certificate identity is the `delivery.yml` workflow on `refs/heads/main`. Issuer is `https://token.actions.githubusercontent.com` |
| Unchanged | Digest equals the digest on the latest Release for that component. The chart keeps the previous digest and the image is not pushed again. Until the first Release exists, there is no previous digest, so the first qualifying publication signs both components |

The database image and `migration.image` (`postgres:16-alpine`) have no row here.

## Chart release

The OCI chart consumers install.

| Field | Rule |
|-------|------|
| Name | `weir` |
| Registry | `oci://ghcr.io/felixzmn/weir/charts/weir` |
| Version | The chart version above |
| Operator digest | New digest if the operator image changed, otherwise the previous release's operator digest |
| API digest | New digest if the API image changed, otherwise the previous release's API digest |
| Migration image | Copied from source `values.yaml`. Not rewritten |
| Signature | Cosign signature over the chart digest, same identity as an image |
| Source commit | The `main` commit this publication built |

Packaging uses a temporary copy of the chart. `charts/weir/Chart.yaml` in git stays the baseline until a person changes it on purpose. The workflow does not commit version bumps.

## GitHub Release

Written only after the chart signature verifies. Tag `v<version>`. Body, one fact per line:

```text
source: <full git commit>
operator: ghcr.io/felixzmn/weir@sha256:<digest>
api: ghcr.io/felixzmn/weir@sha256:<digest>
chart: ghcr.io/felixzmn/weir/charts/weir@sha256:<digest>
```

The next run reads `source`, `operator`, and `api` from the newest such release. A missing line on a release that claims to be current fails the job.

## Publication state

```text
detected → images ready → chart pushed → signed → released
```

| State | Meaning |
|-------|---------|
| detected | Paths classified. A docs-only or workflow-only push ends here with nothing published |
| images ready | Each changed component has a signed digest, or an existing signed work tag was reused. An unsigned digest is not ready |
| chart pushed | The version tag was absent, then `helm push` succeeded |
| signed | `cosign verify` succeeded for the chart digest |
| released | The GitHub Release exists. Consumers may follow this version |

A failure before `released` leaves the previous Release, and therefore the chart consumers follow, unchanged. A retry of the same commit reuses signed work tags and computes the same next version while the Release is absent. If that chart version is already present and its signature verifies, the retry creates the Release and does not push the chart again. If the chart tag is present and the signature does not verify, the retry fails and does not overwrite the tag.

Overlapping pushes do not share a state. The `publish` concurrency group runs one publication at a time, so the second reads the first's Release before choosing a version.

## Dependency proposal

A Dependabot pull request. It is not a publication record.

| Field | Rule |
|-------|------|
| Ecosystem | `gomod`, `npm`, or `github-actions` |
| Dependency | One grouped set of minor and patch updates for an ecosystem, or one major update |
| From / to | Current declared version → newer released version, or the minimum patched version for a security alert |
| Effect on `main` | None until a maintainer merges it and verify passes |
| Isolation | A failed group does not close another ecosystem, a major update, or a security fix |

## Path classes

| Class | Paths | Effect |
|-------|-------|--------|
| Operator input | `cmd/main.go`, `api/`, `internal/controller/`, `internal/fetch/`, `internal/icon/`, `internal/metrics/`, `internal/parse/`, `internal/retire/`, `internal/sanitize/`, `internal/schedule/`, `internal/store/`, `internal/urlhash/`, `go.mod`, `go.sum`, `Makefile`, `hack/ko-build.sh` | Build the operator |
| API input | `cmd/api/`, `internal/api/`, `internal/opml/`, `internal/secrethash/`, `internal/store/`, `web/`, `go.mod`, `go.sum`, `Makefile`, `hack/ko-build.sh` | Build the API, including the reader bundle |
| Chart input | `charts/weir/` | Chart is a publication candidate even if both digests match |
| Ignored | `specs/`, `.specify/`, `.opencode/`, `.github/`, `hack/release/`, `test/`, `db/`, root `README.md`, other root markdown | No image build and no chart publication from these paths alone |
| Unclassified | Anything else | Fail the publish job |

`internal/store/`, `go.mod`, `go.sum`, `Makefile`, and `hack/ko-build.sh` sit in both image classes because both binaries take them as input. Ignored paths never override an input path in the same push: if a push contains both a spec and `web/`, the API still builds.
