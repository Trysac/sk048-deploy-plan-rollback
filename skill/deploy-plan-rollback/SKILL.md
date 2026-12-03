---
name: deploy-plan-rollback
description: "Generate and validate canary or blue/green deployment plans with traffic steps, metric gates, bake times and explicit rollback criteria, including database migration order. File-only."
---

# Deploy Plan & Rollback (Lite)

## When to Use

Activate this skill when the user asks to:
- Plan a canary or blue/green deployment for a service.
- Define explicit rollback criteria, metric gates, and observation (bake) times.
- Validate an existing `deploy-plan.yaml` file.

## Agent Flow

1. Ask for or identify the service name, deployment strategy (`canary` or `bluegreen`), traffic steps, metric gates, and rollback command.
2. Copy the baseline template from `references/plan-template.md` into `deploy-plan.yaml`.
3. Complete the service steps, metric thresholds, bake durations, and rollback block.
4. Run the standalone POSIX awk validator (`scripts/check.awk`) to verify core rules (`SK048-R01`, `SK048-R02`, `SK048-R04`).
5. Fix any reported findings and present the validated deployment checklist.

## Running the Validation Script (No Build Required)

```sh
awk -f skill/deploy-plan-rollback/scripts/check.awk deploy-plan.yaml
```

- Output format: `file:line: RULE message`
- Exit codes: `0` when no findings are found, `1` when findings are detected, `2` on usage error.
