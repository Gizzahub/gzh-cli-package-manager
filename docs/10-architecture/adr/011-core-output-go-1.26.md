# ADR-011 Go 1.26 for CLI output v2

Accepted on 2026-12-30 by the repository owner. This replaces
[ADR-004](004-go-version-requirement.md). The earlier proposal in
[ADR-009](009-go-1.26-version-requirement.md) was rejected without approval.

The shared gzh-cli-core output API requires Go 1.26. Source builds and
module consumers now require Go 1.26.0 or newer, including library users
who do not import the CLI. Existing binaries keep working. Keep the
recommended development toolchain in go.mod and the pure Go constraint.

The compatibility job uses Go 1.26.0 with automatic toolchain selection
disabled and read-only module files. Build, test, vet and the module diff
must pass there to establish compatibility with the minimum compiler.
