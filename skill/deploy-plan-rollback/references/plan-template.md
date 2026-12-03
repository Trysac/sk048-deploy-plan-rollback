# Progressive Deployment Plan Template & Checklist (Lite)

## YAML Plan Template (`deploy-plan.yaml`)

```yaml
service: payments-api
strategy: canary
owner: release-engineering
channel: "#release-ops"
steps:
  - name: canary-5
    traffic: 5
    bake: 10m
  - name: canary-25
    traffic: 25
    bake: 15m
  - name: canary-50
    traffic: 50
    bake: 15m
  - name: canary-100
    traffic: 100
    bake: 30m
gates:
  - name: error-rate-slo
    metric: http_requests_5xx_ratio
    threshold: "< 0.01"
    window: 5m
rollback:
  condition: "http_requests_5xx_ratio >= 0.01 for 5m"
  threshold: "5xx >= 1%"
  command: "kubectl rollout undo deployment/payments-api"
  owner: release-engineering
```

## Core Lite Rules Checklist

- [ ] **SK048-R01**: `rollback:` defines `condition`, `threshold`, and `command`.
- [ ] **SK048-R02**: Every item in `gates:` defines a non-empty `metric` and `threshold`.
- [ ] **SK048-R04**: Every item in `steps:` defines a positive `bake` observation duration.
