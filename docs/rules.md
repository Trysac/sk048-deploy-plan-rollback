# Validation Rules (`SK048`)

Every rule has severity `error` and causes `deployplan validate` to exit with code `1`.

## `SK048-R01` — Missing explicit rollback criteria

- **What**: Verifies that `rollback.condition`, `rollback.threshold`, and `rollback.command` are present and non-empty.
- **Why**: Improvised rollbacks during an incident increase mean time to recovery (MTTR).
- **Fix**: Populate `rollback:` with an exact metric condition, abort threshold, and executable rollback command.
- **Heuristic caveat**: Validates presence and non-emptiness of the fields; does not execute or dry-run the shell command against a cluster.

## `SK048-R02` — Gate without metric or threshold

- **What**: Verifies at least one gate exists under `gates:` and every gate specifies both `metric` and `threshold`.
- **Why**: Progressive steps without quantitative approval criteria turn canary rollouts into blind timers.
- **Fix**: Define `metric` (e.g., `http_requests_5xx_ratio`) and `threshold` (e.g., `"< 0.01"`) for every gate.
- **Heuristic caveat**: Checks syntactic completeness of metric and threshold strings without querying a live time-series database.

## `SK048-R03` — Canary traffic jump greater than 50%

- **What**: For `strategy: canary`, checks that no single step increases traffic by more than 50 percentage points over the previous step (starting from 0%).
- **Why**: Jumping directly from 10% to 80% exposes the majority of production traffic before intermediate load effects are observed.
- **Fix**: Add intermediate traffic steps (for example, `5 -> 25 -> 50 -> 100`).
- **Heuristic caveat**: Applies only when `strategy: canary`; `bluegreen` cutovers intentionally switch `0 -> 100`.

## `SK048-R04` — Missing observation (bake) time

- **What**: Verifies that every step under `steps:` defines a positive `bake` duration (`10m`, `300s`, `1h`).
- **Why**: Metrics need time to accumulate statistically significant sample sizes at each traffic weight.
- **Fix**: Add a positive `bake:` duration (such as `10m` or `15m`) to each step.
- **Heuristic caveat**: Checks that the duration is positive; minimum safe bake window depends on service request volume.

## `SK048-R05` — Backward-incompatible migration without expand/contract

- **What**: Detects destructive schema operations (`DROP COLUMN`, `DROP TABLE`, `RENAME COLUMN`, `ALTER COLUMN`, `NOT NULL`, or `backward_compatible: false`) lacking `pattern: expand-contract`.
- **Why**: During canary or blue/green rollouts, both old and new application versions run concurrently against the same database.
- **Fix**: Split the change into an expand phase and a post-cutover contract phase, and annotate `pattern: expand-contract`.
- **Heuristic caveat**: Uses keyword matching on SQL statements and descriptions.

## `SK048-R06` — Blue/green without reverse switchback plan

- **What**: For `strategy: bluegreen`, requires `rollback.reverse_switchback` to specify how the previous environment is kept warm and switched back.
- **Why**: If the blue slot is torn down or scaled to zero immediately on cutover, instant rollback is impossible.
- **Fix**: Document warm-standby retention and selector switchback under `rollback.reverse_switchback`.
- **Heuristic caveat**: Textual check on the plan field.

## `SK048-R07` — Missing responsible owner or communication channel

- **What**: Requires both `owner` (top-level or `rollback.owner`) and `channel` to be non-empty.
- **Why**: Unclear ownership delays incident response during failed rollouts.
- **Fix**: Set `owner` and `channel` at the top of `deploy-plan.yaml`.
- **Heuristic caveat**: Does not verify handle existence in external chat systems.

## `SK048-R08` — Non-monotonic traffic steps

- **What**: Requires each step's `traffic` percentage to be strictly greater than the preceding step.
- **Why**: Decreasing or duplicate traffic steps indicate an inverted or copy-pasted rollout schedule.
- **Fix**: Order `steps:` in strictly ascending traffic percentages.
- **Heuristic caveat**: Evaluates step order as written in the YAML file.
