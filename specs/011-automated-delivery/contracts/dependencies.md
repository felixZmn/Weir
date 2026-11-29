# Contract: Dependency Proposals

File: `.github/dependabot.yml`, version 2.

## Ecosystems

| Ecosystem | Directory | Schedule | Open pull request limit |
|-----------|-----------|----------|-------------------------|
| `gomod` | `/` | weekly | 20 |
| `npm` | `/web` | weekly | 20 |
| `github-actions` | `/` | weekly | 20 |

Each ecosystem has a `minor-and-patch` group for version updates. The group matches every dependency and includes only `minor` and `patch`. A major update is not in that group, so it stays its own pull request. There is no `multi-ecosystem-groups` entry and no `ignore`. `applies-to` is `version-updates`, so security updates stay on the alert path.

Do not add `helm` or `docker`. Those ecosystems would propose image tag changes inside `charts/weir` and `test/oidc/compose.yaml`, including the Postgres images this automation must leave alone.

## One proposal

Minor and patch version updates for one ecosystem share one pull request. Go modules, npm packages, and GitHub Actions stay in separate pull requests. A major update of any one dependency is its own pull request. Transitive Go and npm dependencies move only because a direct declaration moved.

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
