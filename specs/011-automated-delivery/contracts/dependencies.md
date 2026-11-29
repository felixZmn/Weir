# Contract: Dependency Proposals

File: `.github/dependabot.yml`, version 2.

## Ecosystems

| Ecosystem | Directory | Schedule | Open pull request limit |
|-----------|-----------|----------|-------------------------|
| `gomod` | `/` | weekly | 20 |
| `npm` | `/web` | weekly | 20 |
| `github-actions` | `/` | weekly | 20 |

No `groups`. No `multi-ecosystem-groups`. No `ignore`. Major updates are proposals too.

Do not add `helm` or `docker`. Those ecosystems would propose image tag changes inside `charts/weir` and `test/oidc/compose.yaml`, including the Postgres images this automation must leave alone.

## One proposal

Each open version pull request updates one direct dependency. A module, an npm package, and an action are separate proposals even when they are detected on the same day. Transitive Go and npm dependencies move only because a direct declaration moved.

## Security fixes

Repository settings that make this contract true, and that are not expressed in the YAML file:

- Dependency graph enabled
- Dependabot alerts enabled
- Dependabot security updates enabled

A public advisory for a direct dependency in one of the three ecosystems opens a security pull request without waiting for Monday. GitHub's version-update cooldown does not apply to security updates. Security pull requests use GitHub's own cap of 10 open security pull requests, separate from the version limit above.

## What a proposal must not do

- It must not merge itself.
- It must not publish an image or a chart. The pull request runs the verify job only.
- It must not close or block another dependency proposal. The version limit of 20 is there so one stuck pull request is not the only available slot. If that limit is reached, Dependabot stops opening further version proposals until one is merged or closed; that pause is reported by GitHub and is not a deletion of the proposals already open.
- It must not edit `image.digest`, `image.tag`, `api.image`, or `migration.image`.

## After merge

A merged proposal is an ordinary push to `main`. Publication follows [delivery.md](./delivery.md). A Go or npm change that alters an image digest publishes that image. An Actions-only change is under `.github/` and publishes nothing.
