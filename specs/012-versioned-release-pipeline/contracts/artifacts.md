# Contract: Published Artifacts and Consumer View

## Registry layout

| Artifact | Location | Tags or version |
|----------|----------|-----------------|
| Operator image | `ghcr.io/felixzmn/weir/operator` | `X.Y.Z`, `sha-<first 12 hex of commit>` |
| API and web image | `ghcr.io/felixzmn/weir/api` | `X.Y.Z`, `sha-<first 12 hex of commit>` |
| Chart | `oci://ghcr.io/felixzmn/weir/charts/weir` | `X.Y.Z` |

All three are private. Neither image tag is moved or deleted once set. The old package `ghcr.io/felixzmn/weir` is no longer written to.

The database image and the migration helper image (`postgres:16-alpine`) are not built or published here.

## Image push rules

For each image, with the commit's full sha `C` and short form `S = sha-<12 hex of C>`:

| State found | Action |
|-------------|--------|
| `S` absent, `X.Y.Z` absent | Build, push `S`, retag `X.Y.Z` to the same digest |
| `S` present, `X.Y.Z` absent | Do not rebuild. Retag `X.Y.Z` to the digest of `S` |
| `S` present, `X.Y.Z` present, same digest | Identical. Skip |
| `X.Y.Z` present, and `S` absent or at another digest | Conflict. Fail naming the image and version. Change nothing |

After push or skip, `cosign verify` runs against the digest. If no verifiable signature exists, the script signs the digest, then verifies again. A signing or verification failure fails the run (FR-017a). Images are pushed to the registry only from `main`.

## Chart rules

The chart is packaged from a temporary copy of `charts/weir`:

1. Add `annotations."org.opencontainers.image.revision": C` to the copy's `Chart.yaml`.
2. `helm package <copy> --version X.Y.Z --app-version X.Y.Z`.

`values.yaml` is not edited. The repository's `Chart.yaml` and `values.yaml` are never changed by a release.

| State found | Action |
|-------------|--------|
| Chart `X.Y.Z` absent | Package, `helm push`, sign, verify |
| Present and `helm show chart --version X.Y.Z` shows revision `C` | Identical. Skip push. Verify; sign first if no signature exists |
| Present with another or no revision | Conflict. Fail naming the chart version. Change nothing |

## Chart defaults

| Value | Default in the tree | Result in a published chart `X.Y.Z` |
|-------|---------------------|-------------------------------------|
| `image.repository` | `ghcr.io/felixzmn/weir/operator` | Same |
| `image.tag` | `""` | Image `…/operator:X.Y.Z` |
| `api.image.repository` | `ghcr.io/felixzmn/weir/api` | Same |
| `api.image.tag` | `""` | Image `…/api:X.Y.Z` |
| `image.digest`, `api.image.digest` | `""` | Optional consumer override. A set digest wins over a tag |
| `image.pullSecrets` | `regcred` | Same. Consumers supply their own pull secret |
| `migration.image` | `postgres:16-alpine` | Same |

Image reference order: digest if set, else explicit tag if set, else the chart's appVersion. The retire Job uses the operator reference. `Chart.yaml` in the tree has `version: 0.0.0-dev` and `appVersion: "0.0.0-dev"`, so a local checkout renders `…:0.0.0-dev` and does not name a real release.

## Signing

| Artifact | Signed object | Verify with |
|----------|---------------|-------------|
| Each image | Digest | `cosign verify <repo>@<digest>` |
| Chart | Chart digest | `cosign verify ghcr.io/felixzmn/weir/charts/weir@<digest>` |

Certificate identity: `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main`. Issuer: `https://token.actions.githubusercontent.com`. The identity is the same for push and `workflow_dispatch` runs on `main`.

## Release notes

Created last by `gh release create vX.Y.Z --target <commit>`. Title `vX.Y.Z`. Body:

```text
## Changes
- <short sha> <subject>        # one line per counted commit, skip-release commits omitted

## Images
operator: ghcr.io/felixzmn/weir/operator:X.Y.Z@sha256:<digest>
api:      ghcr.io/felixzmn/weir/api:X.Y.Z@sha256:<digest>

## Chart
oci://ghcr.io/felixzmn/weir/charts/weir --version X.Y.Z   (sha256:<digest>)

## Verify
cosign verify <ref> --certificate-identity <identity> --certificate-oidc-issuer <issuer>
```

If the tag exists with no Release (a rerun after a failure), `gh release create --verify-tag` is used. If the Release exists, the step is skipped.

## Consumer view

An operator or GitOps tool needs only the chart version:

```bash
helm install weir oci://ghcr.io/felixzmn/weir/charts/weir --version X.Y.Z \
  --set auth.issuer=... --set auth.audience=...
```

No image tag or digest is set. The cluster needs a pull secret named `regcred` (or `image.pullSecrets` set to the operator's own). Flux or Argo CD can follow a semver range on the chart. Upgrades of a live cluster are not performed by this project.
