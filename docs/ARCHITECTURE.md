# Architecture

## Overview

`deploy-plan-rollback` is a deterministic, zero-dependency Go library and CLI that generates, validates, and renders progressive deployment plans.

## Components

1. **Parser**: Implements `ParseYAML` with an enforced `MaxInputBytes` (1 MiB) limit. It converts block-structured YAML into `Plan`, `Step`, `Gate`, `Rollback`, and `Migration` structs.
2. **Validator**: A pure function implementation of rules `SK048-R01` through `SK048-R08`. It sorts findings deterministically by `(Rule, Line, Message)`.
3. **Renderer**: Implements `RenderChecklist`, `FormatValidationJSON`, and `FormatValidationMarkdown` for consistent output.
4. **CLI**: Wrappers `deployplan` and `deploy-plan-rollback` that execute validation and rendering, returning standard exit codes.
5. **Skill Packs**: Contains `skill/deploy-plan-rollback` (Lite) and `pro/deploy-plan-rollback` (Pro) which provide standalone `awk` scripts for rule validation without needing the Go binary.