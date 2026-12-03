# Project record

## Objective

Generate and validate canary or blue/green deployment plans with traffic steps, metric gates, bake times, and explicit rollback criteria, including database migration order. The utility is file-only.

## Scope

- Implementing the public API documented in [README.md](README.md).
- Validating rules `SK048-R01` to `SK048-R08` via CLI and library.
- Generating standard deployment plan templates.
- Supporting both Lite (POSIX awk) and Pro (comprehensive flows) skill packs.

## Out of Scope

- Executing live rollouts (e.g., Argo Rollouts, Flagger, Spinnaker).
- Querying real-time monitoring systems for metric data.
- Managing feature flag toggles.

## Effort metrics

| Metric | Value |
|---|---|
| Tokens (input / output) | 1644631 / 37744 |
| Hours (human) | pending measurement |
| Cost (USD) | 1.0869 |

## Factory run sk048 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | google/gemini-4-argon | yes | 6778 | 33568 | 0 | 0 | 0.6985 |
| 2026-12-03 | fix-1 | google/gemini-3.8-flash | no | 74413 | 395 | 0 | 185480 | 0.0712 |
| 2026-12-03 | fix-2 | google/gemini-3.8-flash | no | 129210 | 843 | 0 | 534666 | 0.1402 |
| 2026-12-03 | fix-3 | google/gemini-3.8-flash | no | 106641 | 881 | 0 | 408387 | 0.1139 |
| 2026-12-03 | fix-4 | google/gemini-3.8-flash | no | 64374 | 296 | 0 | 129158 | 0.0591 |
| 2026-12-03 | docs | google/gemini-3.1-flash-lite | no | 5524 | 1761 | 0 | 0 | 0.0040 |

Total: $1.0869. Prices: vertex line, as measured by its adapter. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
