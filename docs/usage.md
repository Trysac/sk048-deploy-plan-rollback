# CLI Usage (`deployplan` / `deploy-plan-rollback`)

The CLI operates strictly on local YAML files with deterministic output, zero network calls, and zero environment variable reads.

## Commands

### 1. `init`

Generate a compliant baseline deployment plan for a service:

```bash
deployplan init --strategy canary|bluegreen --service <name> [--out deploy-plan.yaml]
```

Flags:
- `--strategy`: `canary` (default) or `bluegreen`.
- `--service`: Target service identifier (required).
- `--out`: Output path. Writes to stdout when omitted.

### 2. `validate`

Validate a YAML deployment plan against rules `SK048-R01` through `SK048-R08`:

```bash
deployplan validate <plan.yaml> [--format json|md]
```

Flags:
- `--format`: `json` (default) or `md`.

### 3. `render`

Render a deployment plan into a step-by-step release and rollback checklist:

```bash
deployplan render <plan.yaml> [--format md|json]
```

Flags:
- `--format`: `md` (default) or `json`.

## Exit codes

- `0`: Command succeeded with zero findings.
- `1`: One or more validation rules (`SK048-R01`..`SK048-R08`) failed.
- `2`: CLI usage error, missing file, or invalid YAML syntax.
