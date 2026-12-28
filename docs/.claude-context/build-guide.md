# Build Guide - gzh-cli-package-manager

## Build & Development

```bash
# Build binary (outputs to build/gz-pm)
make build

# Build for all platforms (macOS, Linux, Windows)
make build-all

# Install to ~/.local/share/ce/bin (override with BINDIR=...)
make install

# Run in development mode
make dev ARGS="--version"

# Watch for changes and rebuild (requires entr)
make watch
```

## Code Quality

```bash
# Format code (required before commits)
make fmt

# Run go vet
make vet

# Run linter (golangci-lint required)
make lint

# Auto-fix linting issues
golangci-lint run --fix

# Run all quality checks (fmt + lint + test)
make quality

# Full CI validation (includes coverage)
make ci-local
```

## Project Information

```bash
# Display version, git commit, build date
make version

# Display build configuration
make info

# Clean build artifacts
make clean
```

## CGO Policy

Use pure Go dependencies. From the repository root, run `CGO_ENABLED=0 make build`
to check that the CLI builds without CGO for the current target. A successful
build does not establish compatibility with every release platform.

The [snapshot builder](../../scripts/release/snapshot-archives.sh) sets
`CGO_ENABLED=0` explicitly. The [local build](../../.make/build.mk) inherits
the Go environment.

## Binary Output

- **Binary name**: `gz-pm`
- **Output location**: `build/gz-pm`
- **Platforms**: macOS, Linux (Ubuntu/Arch), Windows (WSL2)

## Quick Reference

See [Running Tests](testing-guide.md#running-tests) for test targets and scope.

```bash
# Binary location after build
./build/gz-pm version

# Directory structure
cmd/gz-pm/           # CLI entry point (Presentation)
pkg/domain/          # Business logic (NO external deps)
pkg/application/     # Use cases (orchestration)
pkg/infrastructure/  # Adapters, repos (external integrations)
internal/            # Private utilities
docs/                # Documentation
```
