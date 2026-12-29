# Contributing to Authentik Kubernetes Operator

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## Development Prerequisites

- Go 1.26+
- Make
- Docker (for building container images)
- [golangci-lint](https://golangci-lint.run/) v2.11+
- A Kubernetes cluster (for testing)
- An Authentik instance with API access (for e2e testing)

## Setting Up Your Development Environment

1. Clone the repository:
   ```bash
   git clone https://github.com/JeffResc/authentik-k8s-operator.git
   cd authentik-k8s-operator
   ```

2. Generate code and manifests:
   ```bash
   make generate manifests
   ```

3. Set up environment variables for local runs:
   ```bash
   export AUTHENTIK_URL=https://authentik.example.com
   export AUTHENTIK_TOKEN=your-api-token
   ```

## Running Tests

```bash
# Run all tests
make test

# Run tests with verbose output
go test ./... -v

# Run tests for a specific package
go test ./internal/template/... -v
```

### Chaos Tests

The tests in `internal/chaos` run the controllers against a fake Authentik and a
fake Kubernetes API while they inject faults. They need no cluster. Time is
virtual, so an outage of several hours takes milliseconds.

```bash
# Run the chaos tests
make test-chaos

# Run more random fault schedules, or replay one
CHAOS_SEEDS=60 go test ./internal/chaos/ -run TestSoak
CHAOS_SEED=7 go test ./internal/chaos/ -run TestSoak -v
```

## Code Style

This project uses `golangci-lint` with the configuration in `.golangci.yaml`. Before submitting a PR, ensure your code passes all checks:

```bash
# Format code
make fmt

# Run static analysis
make vet

# Run the full linter suite
golangci-lint run --timeout=5m ./...
```

## Pull Request Requirements

- All CI checks must pass (lint, build, tests)
- Include tests for new functionality
- Keep PRs focused — one logical change per PR

## Commit messages

This project uses [Conventional Commits](https://www.conventionalcommits.org/)
on PR titles (squash-merged into `main`). The commit type drives the next
version when releases are cut:

- `feat:` → minor bump (`0.1.0` → `0.2.0`)
- `fix:` → patch bump (`0.1.0` → `0.1.1`)
- `feat!:` or a `BREAKING CHANGE:` footer → major bump
- `chore:`, `docs:`, `refactor:`, `test:`, `ci:` → no version bump, still
  shown in the changelog

Examples:

```
feat(controller): reconcile group memberships
fix(authentik): handle 5xx during template render
chore(deps): bump controller-runtime to v0.20.0
```

## Building

```bash
# Build the binary
make build

# Build the Docker image
make docker-build IMG=my-registry/authentik-operator:latest

# Package the Helm chart
make helm-package
```

## Project Structure

```
├── api/v1alpha1/          # CRD type definitions
├── cmd/                   # Entry point
├── config/                # Kubernetes manifests (CRDs, RBAC)
├── charts/                # Helm chart
├── hack/                  # Scripts (e2e tests, boilerplate)
├── internal/
│   ├── authentik/         # Authentik API client
│   ├── chaos/             # Chaos tests
│   ├── controller/        # Reconciliation logic
│   └── template/          # Secret template rendering
```
