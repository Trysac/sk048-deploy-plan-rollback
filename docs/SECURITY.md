# Security Model

## Threat Model

- **Untrusted YAML Input**: The parser enforces a 1 MiB limit on input and uses non-recursive parsing to prevent memory exhaustion or billion-laughs expansion attacks.
- **No Code Execution**: Rollback commands and SQL migration statements are treated as inert text strings and are never executed by the utility.
- **No Network or Environment Access**: Neither the Go binary nor the POSIX `awk` scripts access environment variables, network sockets, or external filesystems beyond the provided input file.