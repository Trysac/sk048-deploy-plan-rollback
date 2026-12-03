# deploy-plan-rollback

This utility generates, validates, and renders progressive canary or blue/green deployment plans. It ensures plans contain traffic steps, metric gates, bake times, database migration ordering, and explicit rollback criteria.

## Install

```bash
go install github.com/Trysac/sk048-deploy-plan-rollback/cmd/deployplan@latest
```

## Usage

```go
import "github.com/Trysac/sk048-deploy-plan-rollback/pkg/deployplanrollback"

yamlText, _ := deployplanrollback.GenerateTemplate("canary", "payments-api")
plan, _ := deployplanrollback.ParseYAML([]byte(yamlText))
report := deployplanrollback.Validate(plan, "deploy-plan.yaml")
fmt.Println(report.Service, report.Strategy, report.Valid, len(report.Findings))
```

## Public API Summary

- `GenerateTemplate(strategy, service)`: Returns a YAML string skeleton.
- `ParseYAML([]byte)`: Returns a `Plan` struct or error.
- `Validate(plan, filename)`: Returns validation findings (rules SK048-R01 to SK048-R08).

## Why not Argo Rollouts or Flagger

While robust, those tools require complex Kubernetes operators and runtime dependencies. This utility is a zero-dependency, file-only Go library for CI-time validation, making it suitable for lightweight release checklists where execution is handled by human operators or external scripts.

## Exit codes

- `0`: Plan is valid with no findings.
- `1`: Validation findings detected (rules SK048-R01 through SK048-R08).
- `2`: Usage error, unreadable file, or malformed YAML input.

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model.