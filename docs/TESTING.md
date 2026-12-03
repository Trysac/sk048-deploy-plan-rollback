# Testing Strategy

- **Fixture Isolation**: Each rule from `SK048-R01` to `SK048-R08` has dedicated positive (`r0X_pass.yaml`) and negative (`r0X_fail.yaml`) fixtures in `testdata/fixtures/`. Tests copy these to a temporary directory before execution to prevent mutation of source files.
- **Determinism**: Tests execute `validate` and `render` twice per input and assert that outputs are byte-identical.
- **Boundary Coverage**: Test suite explicitly covers oversized inputs, invalid syntax, flow YAML, and missing required plan fields. All tests are contained within the standard Go `testing` package.