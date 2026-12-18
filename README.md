# go-archcheck

**A lightweight architecture dependency validator for Go projects.**

`go-archcheck` is a command-line tool that analyzes Go package dependencies and detects architectural violations based on configurable dependency rules.

Its initial goal is to help developers enforce Clean Architecture principles by preventing inner layers from depending on outer layers.

## Features

- 🔍 Automatic Go package discovery.
- 🏗️ Layer detection based on package paths.
- 🚫 Detection of forbidden dependencies between architectural layers.
- 📍 Precise violation reporting with file names and line numbers.
- ⚡  Lightweight implementation using Go's standard library.
- 🔧 Suitable for CI/CD integration through exit codes.

## Installation

Install using `go install`:

```bash
go install github.com/pabloesdev1/go-archcheck@latest
```

Make sure your Go binary directory is included in your system's `PATH`.

## Usage

Run the validator from the root directory of your Go project:

```bash
go-archcheck
```

Or explicitly specify the packages to analyze:

```bash
go-archcheck ./...
```

## Supported Layers

The initial version recognizes the following architectural layers:

| Layer | Description |
|---|---|
| `domain` | Business entities, rules and repository contracts. |
| `application` | Use cases and application services. |
| `infrastructure` | External services, databases and repository implementations. |
| `presentation` | HTTP handlers, controllers and delivery mechanisms. |
| `cmd` | Application entry points and dependency composition. |

## Dependency Rules

The default dependency rules follow a simplified Clean Architecture approach:

| Layer | Allowed Dependencies |
|---|---|
| Domain | None |
| Application | Domain |
| Infrastructure | Domain, Application |
| Presentation | Domain, Application |
| CMD | All layers |

Dependencies between packages belonging to the same layer are also allowed.

### Valid dependency

```go
// internal/application/services/order.go

package services

import "myapp/internal/domain/entities"

type OrderService struct {
    // ...
}
```

### Invalid dependency

```go
// internal/application/services/order.go

package services

import "myapp/internal/infrastructure/database"
```

Application should not directly depend on Infrastructure.

## Example Output

When no violations are found:

```text
Analyzing architecture...

PASS: No architecture violations found.
```

When an architectural violation is detected:

```text
Analyzing architecture...

FAIL: internal/application/services/order.go:5
  application cannot import infrastructure

  Import: myapp/internal/infrastructure/database

Found 1 architecture violation(s).
```

The command returns exit code `1` when architectural violations are detected, making it suitable for automated pipelines
