---
name: docs-and-examples
description: Update Terraform Registry documentation, templates, examples, and schema descriptions using tfplugindocs and scripts/strip-doc-headers.go.
---

# Docs and Examples Runbook

## Rules

- `docs/**/*.md` is fully generated (`make generate` cleans and re-renders `docs/`). **Never** hand-edit files under `docs/`.
- Edit the source files instead:
  - Provider overview and auth docs: `templates/index.md.tmpl`
  - Migration guide: `templates/guides/migration_guide.md`
  - Usage & import examples: `examples/provider/*.tf`, `examples/resources/*/{resource.tf,import.sh}`, `examples/data-sources/*/data-source.tf`
  - Resource/data source attribute descriptions: `Description` fields in `internal/provider/*.go`
- Keep MPL-2.0 copyright headers intact inside `examples/` source files. `scripts/strip-doc-headers.go` runs automatically during `make generate` to remove leading `# Copyright` / `# SPDX-License-Identifier:` lines only inside fenced code blocks in generated `docs/`.

## Workflow

1. Edit the appropriate template, example, or Go schema description.
2. Run `make generate` (formats `examples/`, builds the provider, runs `tfplugindocs`, and runs `scripts/strip-doc-headers.go`).
3. Verify cleanliness and compliance:
   - Run `make generate` a second time and verify `git diff --exit-code docs/` is clean.
   - Run `git grep "Copyright (c) HashiCorp" docs/` and confirm **0 matches**.
   - Run `go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs validate` and confirm **0 validation errors**.
   - Confirm `examples/` still retains MPL-2.0 headers.
