# eco-backup-disaster-recovery

A checksum and path validator for backup restore manifests.

## What this project does

A Go starter that validates a backup manifest and creates a deterministic restore plan. It never writes files or executes a restore.

## What you will find

- A small, typed domain library implementing the core behavior.
- A runnable command-line example with no external service dependency.
- Focused tests for the supported behavior and important invalid inputs.
- CI checks and short design/development notes.

## Requirements

- Go 1.25 or newer.

## Run the example

```powershell
go run ./cmd/demo
```

## Validate changes

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Boundaries

This repository is a working starter, not a production-ready platform. The README and [architecture notes](docs/architecture.md) describe what is intentionally out of scope. No license is granted by this repository unless one is added separately.

## Documentation

- [Architecture](docs/architecture.md)
- [Development](docs/development.md)
