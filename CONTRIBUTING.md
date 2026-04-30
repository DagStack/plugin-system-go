# Contributing

## Development environment

```bash
git clone https://github.com/dagstack/plugin-system-go.git
cd plugin-system-go
go mod tidy
```

## Workflow

- **Base branch**: `main`.
- **Feature branches**: `feature/<topic>` (e.g., `feature/phase-2-mcp-stdio`).
- **PRs** target `main`; one PR equals one logical change.
- **Commit style**: conventional commits (`feat:`, `fix:`, `refactor:`, `test:`, `docs:`) or phase-tagged (`phase-2:`).

## Identity

- `user.name = "Evgenii Demchenko"`
- `user.email = "demchenkoev@gmail.com"` (dagstack/* uses a personal identity, not a corporate one).

## Pre-PR checks

```bash
make lint       # go vet + gofmt -s -l (must be empty)
make test       # go test -race -count=1 ./...
make coverage   # go test -coverprofile=coverage.out ./... && go tool cover -func coverage.out
```

Coverage target: **≥80%** (Phase 1 baseline at 95.9%).

## Versioning

Releases are git tags `vX.Y.Z`. The `mirror.yml` workflow snapshots `main` plus all semver tags onto `github.com/dagstack/plugin-system-go`; `go.dagstack.dev/plugin-system` is a vanity URL backed by that mirror.

Pre-1.0 versions follow `0.N.M` plus `-rc.N` for pre-releases.
