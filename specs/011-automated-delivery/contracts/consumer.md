# Contract: Chart Consumers

This is the install surface after a release exists. The unpackaged chart in git remains usable for local template checks; its `digest` fields stay empty and its tags still render.

## Discover and install

```bash
helm upgrade --install weir oci://ghcr.io/felixzmn/weir/charts/weir \
  --version <version> \
  --namespace weir --create-namespace \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

`<version>` is the chart version without a `v` prefix. The command does not set `image.tag` or `api.image.tag`. Flux `HelmRepository` or Argo CD OCI sources use the same URL and version.

Required cluster prerequisites are unchanged: Crunchy PGO, a storage class, and OIDC settings. This repository does not install or upgrade the consumer's cluster.

## What the release pins

Rendered operator and API containers use `ghcr.io/felixzmn/weir@sha256:<digest>` from the chart values. The retire job uses the operator digest. The migration job stays on the chart's `migration.image` value, which publication does not rewrite.

`helm show values oci://ghcr.io/felixzmn/weir/charts/weir --version <version>` shows those digests. They match the `operator` and `api` lines on GitHub Release `v<version>`.

## Verify before install

```bash
cosign verify ghcr.io/felixzmn/weir@sha256:<digest> \
  --certificate-identity https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The same command with the chart digest verifies the chart. A digest that fails this check is not a digest the published chart is allowed to contain.

## Local chart

`helm template` of `charts/weir` with an empty digest renders `repository:tag`, which is how a developer points at a locally built image. Setting `image.digest` or `api.image.digest` renders `repository@digest` for that component only. The API does not inherit the operator digest. An empty API repository still inherits `image.repository`.
