# AGENTS.md

## Scope & Guardrails

`parente/terraform-provider-googleworkspace` is an independent, **continual stabilization fork** of the archived `hashicorp/terraform-provider-googleworkspace` repository, published as `parente/googleworkspace` on the Terraform Registry.

- **In scope:** Keeping the existing **13 resources** and **14 data sources** building and working across Go toolchain, Terraform Plugin SDK v2, GitHub Actions, and Google Workspace API client updates (`admin/directory/v1`, `groupssettings/v1`, `chromepolicy/v1`, `gmail/v1`).
- **Out of scope:** New resources, new data sources, new features, or expanding Google Workspace API coverage. GitHub Issues are intentionally disabled.
- Never add tests requiring live Google Workspace credentials or external network access.

## Repository Layout

- `main.go` — provider binary entry point and `go:generate` directives (`terraform fmt` + `tfplugindocs`).
- `internal/provider/` — provider config, resources, data sources, transports, and offline unit tests (`mock_server_test.go`).
- `templates/` — `tfplugindocs` templates (`index.md.tmpl`, `guides/migration_guide.md`).
- `examples/` — Terraform and import examples embedded into docs (keep MPL-2.0 headers here).
- `docs/` — **generated** registry docs (never hand-edit; regenerate with `make generate`).
- `scripts/` — `gofmtcheck.sh`, `strip-doc-headers.go` (strips copyright headers only inside fenced code blocks in `docs/`), and `toolchain/` (cooldown-aware Go/Terraform/`golangci-lint` version resolver).
- `.github/` — `CI`, `Dependabot`, `Dependabot Auto-Merge`, `Release Please`, `Release`, and `Monthly Maintenance` workflows.
- `.agents/skills/` — reusable task runbooks (`monthly-maintenance`, `docs-and-examples`).
- `.agents/plans/` — dated design plans and history (`YYYYMMDD-<name>.md`). Check each plan's `Status:` header; do not treat completed plans as active tasks.

## Common Commands

```shell
make build      # Check formatting and install the provider binary
make fmt        # Format all Go files (gofmt -w -s .)
make fmtcheck   # Verify Go formatting
make lint       # Run golangci-lint across ./... using .golangci.yml
make generate   # Regenerate docs/ via tfplugindocs and strip headers from rendered code blocks
make test       # Run offline unit tests with -race (go test -race -count=1 -timeout=60s ./...)
```

## Testing Rules

- All tests run **100% offline** using `mockWorkspaceServer` (`httptest.Server` + host-rewriting `http.RoundTripper`) and `resource.UnitTest`.
- Keep tests parallel-safe (`t.Parallel()`, per-test mock server) and ensure **0 skipped tests** and **0 failures**.
- Key mock semantics to preserve when updating for Google API client changes:
  - `groupssettings/v1` encodes booleans as `"true"` / `"false"` strings and returns HTTP `ETag` headers.
  - Eventual-consistency polling loops send `If-None-Match` and expect `304 Not Modified` when ETags match.
  - Chrome Policy uses `policySchemas` `GET`, `policies/orgunits:batchModify`, `policies/orgunits:batchInherit`, and `policies:resolve`.

## Licensing & Copyright Headers (MPL-2.0)

See `LICENSE` and `NOTICE`.

- **Existing inherited files:** Preserve `Copyright (c) HashiCorp, Inc.` and `SPDX-License-Identifier: MPL-2.0`; add `Copyright (c) <year> Peter Parente` beneath the original copyright line when modifying the file.
- **Brand-new files:** Include only `Copyright (c) <year> Peter Parente` and `SPDX-License-Identifier: MPL-2.0`.
- **Examples:** Never strip MPL-2.0 headers from `examples/`. `scripts/strip-doc-headers.go` handles rendered `docs/` code blocks automatically during `make generate`.

## Commits & Releases

Use [Conventional Commits](https://www.conventionalcommits.org/):

- `fix:` / `fix(deps):` / `fix(maintenance):` — triggers a patch release PR via `release-please`.
- `chore:`, `ci:`, `docs:`, `test:`, `refactor:` — maintenance commits; do not trigger a release.
- **Squash-only merges:** The repository enforces squash-only merges with `PR_TITLE` as the commit subject and `COMMIT_MESSAGES` in the body. **Each PR title directly determines the release type** parsed by `release-please` (while full branch commit messages remain preserved in the squash commit body on `main`). Always give every PR an accurate Conventional Commit title, and keep release-triggering fixes separate from non-releasing maintenance PRs.
- Releases use `draft: true` in `release-please-config.json` and are GPG-signed and published atomically by `.github/workflows/release.yml` when `vars.RELEASE_ENABLED == 'true'`.

## Pitfalls

- `main` enforces `required_signatures` and required status checks (`Build and Lint`, `Validate Documentation`, `Unit Tests`).
- Never hand-edit files under `docs/`; `make generate` wipes and re-renders `docs/`.
- Check `.agents/skills/monthly-maintenance/SKILL.md` and `.agents/skills/docs-and-examples/SKILL.md` before running maintenance or docs updates.
