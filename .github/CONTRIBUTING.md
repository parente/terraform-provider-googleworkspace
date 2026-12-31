# Contributing

`parente/terraform-provider-googleworkspace` is a **continual stabilization fork** of the archived `hashicorp/terraform-provider-googleworkspace` repository.

## Scope

- **Accepted focus:** Dependency, toolchain, security, documentation, test, and compatibility fixes that keep existing resources and data sources working.
- **Not in scope:** New resources, new data sources, new features, or expanding Google Workspace API coverage.
- GitHub Issues are intentionally disabled.

## Local Development

Prerequisites: Go (see [`.go-version`](../.go-version) and [`go.mod`](../go.mod)), Terraform CLI, and `golangci-lint`.

```shell
make build      # Check formatting and build/install the provider
make fmt        # Format Go files
make fmtcheck   # Verify Go formatting
make lint       # Run golangci-lint across ./...
make test       # Run unit tests
make generate   # Regenerate docs/ via tfplugindocs and strip license headers from rendered code blocks
```

## Documentation

Never hand-edit generated files under `docs/`. Update `templates/`, `examples/`, or schema descriptions in `internal/provider/`, then run `make generate` and commit the updated output.

## Commits & Releases

Use [Conventional Commits](https://www.conventionalcommits.org/):

- `fix:` / `fix(deps):` — bug fixes or Go module updates (triggers a patch release when automated releases are enabled)
- `chore:` / `ci:` / `docs:` / `test:` / `refactor:` — maintenance changes (no release)

This repository enforces **squash-only merges** with the PR title (`PR_TITLE`) as the commit subject and branch commit messages (`COMMIT_MESSAGES`) in the body. Make sure each PR title uses Conventional Commits, as it determines the commit subject on `main` and the resulting release type.

## Licensing & Copyright Headers

All code in this repository is licensed under the Mozilla Public License Version 2.0 (MPL-2.0). See [`LICENSE`](../LICENSE) and [`NOTICE`](../NOTICE).

- **Existing HashiCorp files:** Preserve the original `Copyright (c) HashiCorp, Inc.` and `SPDX-License-Identifier: MPL-2.0` headers; add `Copyright (c) <year> <Author>` beneath the original copyright line when making modifications.
- **New files:** Add only your own copyright notice and `SPDX-License-Identifier: MPL-2.0`.
