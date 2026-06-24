# TASKS.md

State store for session-planner. JSON block is canonical; markdown below is for humans.

```json
{
  "project": "harbinger",
  "updated": "2026-06-24",

  "current_session": {
    "id": "S-003",
    "goal": "Document Backstage support in README (T-005)",
    "task_ref": "T-005",
    "started": "2026-06-24",
    "status": "done",
    "blocker": null
  },

  "backlog": [
    {
      "id": "T-001",
      "title": "Remove cdktf provider",
      "description": "Delete internal/providers/cdktf/ (1728 lines, 12 files), drop cdktf-provider-aws-go and terraform-cdk-go from go.mod/go.sum, remove registration and flag references in cmd/harbinger/main.go, sweep README for cdktf mentions.",
      "size": "M",
      "priority": 1,
      "status": "done",
      "tags": ["cleanup", "providers", "cdktf"]
    },
    {
      "id": "T-002",
      "title": "Build Backstage YAML parser",
      "description": "New package parsing Backstage catalog manifests (kind: Resource), reading annotations to produce []models.ResourceComponent, mirroring internal/annotation/parser's role but sourced from YAML instead of code comments.",
      "size": "M",
      "priority": 2,
      "status": "done",
      "tags": ["feature", "backstage", "parser"]
    },
    {
      "id": "T-003",
      "title": "Wire Backstage parser into CLI",
      "description": "Add a source option in cmd/harbinger/main.go so the Backstage parser can feed components into the existing terraform provider generation flow.",
      "size": "S",
      "priority": 3,
      "status": "done",
      "tags": ["feature", "backstage", "cli"]
    },
    {
      "id": "T-004",
      "title": "Backstage parser tests + fixtures",
      "description": "Unit tests and sample catalog-info.yaml fixtures (kind: Resource) covering annotation-to-ResourceComponent mapping, including malformed/missing-annotation cases.",
      "size": "S",
      "priority": 4,
      "status": "done",
      "tags": ["feature", "backstage", "testing"]
    },
    {
      "id": "T-005",
      "title": "Document Backstage support in README",
      "description": "Usage docs: how to point harbinger at a Backstage catalog file, which annotations map to which terraform module parameters.",
      "size": "S",
      "priority": 5,
      "status": "done",
      "tags": ["docs", "backstage"]
    }
  ],

  "decisions": [
    {
      "id": "D-001",
      "date": "2026-06-17",
      "decision": "Backstage support is decomposed into 4 sub-tasks (T-002..T-005) instead of one L task",
      "rationale": "Original ask (\"add Backstage provider\") was L-sized: new parser, CLI wiring, tests, and docs are separable units of work with different risk profiles.",
      "supersedes": null
    },
    {
      "id": "D-002",
      "date": "2026-06-17",
      "decision": "Backstage support is an input-side parser (parallel to internal/annotation/parser), not a Provider in the internal/providers sense",
      "rationale": "The existing Provider interface (cdktf, terraform) generates output manifests from []models.ResourceComponent. Backstage instead produces ResourceComponents from YAML, then hands off to the existing terraform provider for generation. Naming it a 'provider' in conversation is fine, but it should not implement providers.Provider.",
      "supersedes": null
    },
    {
      "id": "D-003",
      "date": "2026-06-17",
      "decision": "go binary is not on PATH in the Claude Code sandbox on this machine",
      "rationale": "go mod tidy / go build / go test must be run by the user directly, not delegated to Claude, until this changes.",
      "supersedes": null,
      "status": "superseded"
    },
    {
      "id": "D-004",
      "date": "2026-06-18",
      "decision": "go is now installed and runnable directly by Claude (found at /usr/local/go/bin/go, go1.26.4 darwin/arm64)",
      "rationale": "User installed Go in the sandbox. Confirmed via `go version`. Claude can now run go build/go test/go vet itself instead of asking the user to run them.",
      "supersedes": "D-003"
    }
  ],

  "completed": [
    {
      "id": "T-005",
      "title": "Document Backstage support in README",
      "completed_date": "2026-06-24",
      "session_ref": "S-003",
      "notes": "Added a 'Backstage Catalog Source' section to README.md (new TOC entry, placed between Annotation Syntax and Supported Providers): catalog-info.yaml file format example, an annotation-to-component-field mapping table (harbinger.io/provider|module|version, pass-through harbinger.io/* params, spec.owner -> owner param), the duplicate-name-fails-the-run note, and the `--source backstage` CLI usage example. No code changes; doc-only."
    },
    {
      "id": "T-003",
      "title": "Wire Backstage parser into CLI",
      "completed_date": "2026-06-24",
      "session_ref": "S-003",
      "notes": "Added --source/-s flag (default 'annotations') to the generate command in cmd/harbinger/main.go. Extracted dispatch logic into a new loadComponents() function: 'annotations' delegates to the existing parser.ParseProject, 'backstage' delegates to backstage.ParseProject and merges its ModuleConfigs into moduleManifest.Modules (keyed by component.Type, e.g. 'backstage.<name>') so the terraform provider's existing reflection-based module lookup resolves them with zero provider-side changes. TDD: wrote cmd/harbinger/main_test.go first (3 cases: backstage source happy path using internal/backstage/testdata/valid-resource.yaml, unsupported source error, annotations source on an empty dir), watched it fail to compile (loadComponents undefined), then implemented. go build/vet/test clean (examples/example-project has a pre-existing unrelated build failure, confirmed via git stash that it predates this change). Manually smoke-tested end-to-end: harbinger init + generate --source backstage --dry-run against a temp project correctly found and rendered the orders-table component from catalog-info.yaml."
    },
    {
      "id": "T-001",
      "title": "Remove cdktf provider",
      "completed_date": "2026-06-17",
      "session_ref": "S-001",
      "notes": "Deleted internal/providers/cdktf/ (12 files), removed registration + flag text in cmd/harbinger/main.go, rewrote README 'Adding New Modules' guide to use the terraform Module interface (GenerateTerraform) instead of cdktf's GenerateCDKTF, fixed demo/.harbinger/modules.yaml provider default (cdktf -> terraform). go.mod/go.sum cleaned via go mod tidy (run by user, confirmed no cdktf/jsii/constructs-go residue). go build/go test not run by Claude (no go on PATH) — user to verify."
    },
    {
      "id": "T-002",
      "title": "Build Backstage YAML parser",
      "completed_date": "2026-06-18",
      "session_ref": "S-002",
      "notes": "Implemented internal/backstage (manifest.go, parser.go, parser_test.go + testdata fixtures) via superpowers:subagent-driven-development against the 9-task plan at docs/superpowers/plans/2026-06-18-backstage-parser.md. FindCatalogFiles, decodeManifests (multi-doc YAML), buildComponent (annotation-to-ResourceComponent/ModuleConfig mapping, Type namespaced as 'backstage.'+name, harbinger.io/provider|module|version reserved, only terraform supported), ParseProject (entry point, duplicate-name detection across files, skips non-Resource kinds). Each task reviewed (spec+quality) before merge; final whole-branch review (opus) approved with no blocking issues, one cosmetic comment typo fixed. All tests pass, go vet clean, full repo build clean. Merged to main via fast-forward (commit 42c30f6), worktree/branch cleaned up. T-004 (tests+fixtures) folded into this task's TDD output and marked done rather than scheduled separately."
    }
  ]
}
```

## Backlog (human view)

| ID | Title | Size | Priority | Status |
|----|-------|------|----------|--------|
| T-001 | Remove cdktf provider | M | 1 | done |
| T-002 | Build Backstage YAML parser | M | 2 | done |
| T-003 | Wire Backstage parser into CLI | S | 3 | done |
| T-004 | Backstage parser tests + fixtures | S | 4 | done |
| T-005 | Document Backstage support in README | S | 5 | done |

## Decisions

- **D-001**: Backstage work decomposed into T-002..T-005 (was L-sized as one task).
- **D-002**: Backstage is an input parser, not a `providers.Provider` implementation — it feeds the existing terraform provider.
- **D-004**: go is now installed and runnable directly by Claude (`/usr/local/go/bin/go`, go1.26.4) — supersedes D-003.
