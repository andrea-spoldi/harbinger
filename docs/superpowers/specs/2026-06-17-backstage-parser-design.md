# Backstage YAML parser — design

## Context

Harbinger derives infrastructure components from code annotations
(`internal/annotation/parser`), then hands `[]models.ResourceComponent` to a
`providers.Provider` (currently only `internal/providers/terraform`, after the
cdktf provider was removed) to generate manifests.

This adds a second input source: Backstage catalog manifests
(`kind: Resource`) carrying `harbinger.io/*` annotations, e.g.:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Resource
metadata:
  name: orders-table
  annotations:
    harbinger.io/provider: terraform
    harbinger.io/module: company/dynamodb-table
    harbinger.io/profile: small
spec:
  type: dynamodb-table
  owner: team-payments
```

Unlike code-annotation components (which reference modules pre-registered in
`internal/providers/terraform/core` or `.harbinger/modules.yaml`),
`harbinger.io/module` is a **literal Terraform module source** — often a
private/custom module not known to Harbinger's registries ahead of time.

This is an input-side parser, not a `providers.Provider` implementation — see
decision D-002 in `TASKS.md`. It does not implement `providers.Provider` and
does not depend on `internal/providers/terraform`.

## Package layout

New package `internal/backstage/`:

- `manifest.go` — YAML structs for a Backstage entity document:
  ```go
  type BackstageManifest struct {
      APIVersion string   `yaml:"apiVersion"`
      Kind       string   `yaml:"kind"`
      Metadata   Metadata `yaml:"metadata"`
      Spec       Spec     `yaml:"spec"`
  }

  type Metadata struct {
      Name        string            `yaml:"name"`
      Annotations map[string]string `yaml:"annotations"`
  }

  type Spec struct {
      Type  string `yaml:"type"`
      Owner string `yaml:"owner"`
  }
  ```
- `parser.go` — `ParseProject(projectDir string, verbose bool) (*ParseResult, error)`

```go
type ParseResult struct {
    Components    []models.ResourceComponent
    ModuleConfigs map[string]config.ModuleConfig // keyed by Component.Type
}
```

## File discovery

Walk `projectDir` recursively (mirroring how `internal/annotation/parser`
walks for source files). Parse every file named `catalog-info.yaml`
(Backstage's standard convention). Each file may contain multiple
`---`-separated YAML documents — decode with a `yaml.NewDecoder` loop until
`io.EOF`, consistent with how `internal/config/modules.go` already uses
`gopkg.in/yaml.v3`. Skip any document whose `kind` is not `Resource`.

## Annotation mapping

For each `kind: Resource` document:

| Source | Maps to |
|---|---|
| `metadata.name` | `ResourceComponent.Name`, and `ResourceComponent.Type = "backstage." + name` (namespaced so it can't collide with existing registry keys like `s3`/`dynamodb`) |
| `harbinger.io/provider` | Optional; if present must equal `"terraform"` — otherwise a parse error. Absent defaults to terraform (the only registered provider today). |
| `harbinger.io/module` | **Required.** Becomes `ModuleConfig.Source` for this component's `Type` key in `ParseResult.ModuleConfigs`. Missing → parse error. |
| `harbinger.io/version` | Optional. Becomes `ModuleConfig.Version`. |
| any other `harbinger.io/*` annotation | Generic pass-through: strip the `harbinger.io/` prefix, becomes a `ResourceComponent.Parameters` entry (e.g. `profile` → `Parameters["profile"] = "small"`). Harbinger does not interpret the value — the external module decides what it means. |
| `spec.owner` | Optional. Becomes `Parameters["owner"]` — a plain module argument, **not** merged into the generator's shared `tags` block. `terraform.go`'s fallback codegen path unconditionally writes `tags = local.common_tags` after parameters, so reusing the `tags` key would emit a duplicate `tags =` line in the generated HCL. Fixing that generator quirk is out of scope here. |
| `spec.type` | Ignored — Backstage/catalog metadata, not Harbinger config. |

## Integration with the terraform provider (no changes to that package)

`TerraformProvider.Initialize` already has reflection-based code that reads
`moduleManifest.Modules` (a `map[string]config.ModuleConfig`, loaded from
`.harbinger/modules.yaml`) and registers each entry into its internal module
registry with `Source`/`Version` copied over. The CLI wiring (T-003, separate
task) will merge `ParseResult.ModuleConfigs` into `moduleManifest.Modules`
before calling `provider.Initialize`, and concatenate
`ParseResult.Components` with any code-annotation-derived components before
calling `ValidateComponents`/`GenerateManifests`.

This means `internal/backstage` only imports `internal/models` and
`internal/config` — never `internal/providers/terraform` — keeping the
dependency direction clean: input parsers produce data, providers consume it.

Two alternatives were considered and rejected:
- Extending `models.ResourceComponent` with inline `ModuleSource`/`ModuleVersion`
  fields and modifying `terraform.go`'s validate/generate methods to check for
  an override before the registry lookup — more invasive, touches the shared
  model and provider logic for a capability only one input source uses.
- Having `internal/backstage` import `internal/providers/terraform` directly
  and build `terraform.ModuleConfig` values via the provider's `config["modules"]`
  map — functionally similar, but couples an input-side package to a specific
  provider's package.

## Error handling

- Missing `metadata.name` or `harbinger.io/module` → fail the parse for that
  file, with file path and entity name (where known) in the error message.
- `harbinger.io/provider` present but not `"terraform"` → parse error.
- Duplicate `metadata.name` across two different `catalog-info.yaml` files →
  parse error (Backstage names are meant to be unique; silently letting one
  overwrite the other in the registry map would be a footgun).

## Testing

- Fixtures under `internal/backstage/testdata/`:
  - valid single-doc `catalog-info.yaml` (the orders-table example above)
  - multi-doc file mixing a `Component` and a `Resource`
  - missing `harbinger.io/module`
  - missing `metadata.name`
  - unsupported `harbinger.io/provider` value
  - two files with a duplicate `metadata.name`
- Unit tests in `internal/backstage/parser_test.go` drive `ParseProject`
  against a temp dir built from fixtures, asserting on the returned
  `[]models.ResourceComponent` / `map[string]config.ModuleConfig`, and on the
  specific error messages for each failure fixture.
- No changes needed to existing `internal/providers/terraform` tests since
  that package isn't touched.

## Out of scope (tracked separately in TASKS.md)

- T-003: wiring `ParseProject` into `cmd/harbinger/main.go` (merging
  `ModuleConfigs` into the loaded `moduleManifest`, concatenating components,
  any new CLI flags).
- T-005: README documentation for Backstage usage.
- Fixing the `tags`/`Parameters["owner"]` collision risk in
  `terraform.go`'s fallback codegen path, if it's ever needed.
