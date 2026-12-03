# Zero-Dependency Deterministic Block-YAML Parser and Rule Engine for SK048

Status: accepted (generated, pending human review)

## Context

Progressive deployment plans (canary and blue/green) require strict validation of traffic progressions, metric gates, observation bake windows, database migration compatibility, and rollback procedures without external dependencies, network access, or environment reads.

## Decision

Implement a bounded (1 MiB max), line-tracking block-YAML parser and deterministic validator in pure Go standard library covering rules SK048-R01 through SK048-R08, paired with standalone POSIX awk validators for the Lite and Pro skill packs.

## Consequences

The library and CLI compile with zero external modules, report exact 1-based line numbers for every finding, produce byte-identical JSON and Markdown output across runs, and allow Lite and Pro skill users to validate plans without compiling Go.
