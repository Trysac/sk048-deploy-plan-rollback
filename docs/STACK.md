# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Standard toolchain for build, test, and formatting. |
| Go modules | Native dependency management with `go.sum` verification. |
| gofmt + go vet | Standard formatting and static analysis; zero configuration. |
| go test | Native test runner, covering race detection and coverage. |
| govulncheck | Official vulnerability scanning for reachable code. |
| gitleaks | Local secret scanning. |

## Discarded

| Tool | Why not |
|---|---|
| golangci-lint | Excessive dependency size for a single-purpose utility. |
| testify | Retaining zero-dependency status via the standard `testing` library. |
| Makefile | Replaced by pure Go task execution for cross-platform portability. |