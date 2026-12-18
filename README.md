# go-archcheck

**A lightweight architecture dependency validator for Go projects.**

`go-archcheck` is a CLI tool that analyzes Go projects and detects dependency violations between architectural layers based on Clean Architecture principles.

It helps developers identify unwanted dependencies and maintain a clear separation of responsibilities across their codebase.

---

## ✨ Features

- 🔍 **Automatic package discovery** — Finds Go packages using `go list`.
- 🏗️ **Layer detection** — Identifies architectural layers from import paths.
- 🛡️ **Dependency validation** — Checks whether dependencies follow the defined architectural rules.
- 🎨 **Colorful CLI output** — Displays violations and results with clear visual indicators.
- 📍 **Precise violation locations** — Shows the file and line where an invalid dependency was found.
- ⚡ **Lightweight** — Built with Go's standard library and minimal dependencies.

---

## 📦 Installation

Make sure you have Go installed.

```bash
go install github.com/pabloesdev1/go-archcheck@latest
```

Make sure your Go binary directory is included in your system's `PATH`.

Verify the installation:

```bash
go-archcheck --version
```

---

## 🚀 Usage

Navigate to the root directory of your Go project and run:

```bash
go-archcheck
```

You can also explicitly specify the packages to analyze:

```bash
go-archcheck ./...
```

The tool analyzes your project's package imports and validates dependencies between architectural layers.

---

## 🏛️ Supported Architecture

`go-archcheck` recognizes the following architectural layers:

| Layer | Description |
|---|---|
| `domain` | Contains business entities, domain rules, and core abstractions. |
| `application` | Contains use cases and application business logic. |
| `infrastructure` | Contains implementations of external dependencies, persistence, and integrations. |
| `presentation` | Contains HTTP handlers, controllers, and delivery mechanisms. |
| `cmd` | Contains application entry points. |

The tool detects layers based on directory names within Go import paths.

### Example project structure

```text
my-project/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── core/
│   │   ├── domain/
│   │   │   ├── entities/
│   │   │   └── repositories/
│   │   │
│   │   └── application/
│   │       └── usecases/
│   │
│   ├── infrastructure/
│   │   ├── database/
│   │   └── repositories/
│   │
│   └── presentation/
│       └── http/
│
├── go.mod
└── main.go
```

Nested directories are supported. For example, `internal/core/domain` and `internal/core/application` are correctly recognized.

---

## 📐 Dependency Rules

The tool validates dependencies according to the following rules:

| Source Layer | Allowed Dependencies |
|---|---|
| Domain | Domain |
| Application | Application, Domain |
| Infrastructure | Infrastructure, Application, Domain |
| Presentation | Presentation, Application, Domain |
| Cmd | All layers |

### Valid dependencies

```text
Application → Domain
Infrastructure → Application
Infrastructure → Domain
Presentation → Application
Presentation → Domain
Cmd → All layers
```

### Invalid dependencies

```text
Domain → Infrastructure
Domain → Application
Domain → Presentation

Application → Infrastructure
Application → Presentation

Infrastructure → Presentation
Presentation → Infrastructure
```

The objective is to keep the domain independent from external implementation details.

---

## 🎨 CLI Output

`go-archcheck` uses colored terminal output to make architectural violations easier to identify.
<p align="center">
  <img src="assets/go-archcheck-demo.png" alt="go-archcheck CLI demonstration" width="100%">
</p>

*Note: The examples above illustrate the intended CLI presentation. Exact wording and detected package counts depend on the project being analyzed.*

---

## ⚙️ How It Works

`go-archcheck` performs static analysis of Go package imports.

The analysis follows these steps:

1. **Package Discovery** — Uses `go list -json ./...` to discover packages in the project.
2. **Import Extraction** — Uses Go's parser to inspect source files and extract import declarations.
3. **Layer Detection** — Identifies architectural layers from package import paths.
4. **Dependency Validation** — Checks each dependency against the configured architectural rules.
5. **Violation Reporting** — Displays invalid dependencies with their source locations and recommendations.

The tool does not execute application code.

---

## 🛠️ Technology Stack

- Go
- `go/parser`
- `go/token`
- `go/ast`
- `go list`
- `os/exec`
- `github.com/fatih/color`

---

## 📋 Requirements

- Go 1.26 or compatible with the version specified by the project.
- A valid Go module (`go.mod`).
- Run the command from the root directory of the project being analyzed.

---

## 🗺️ Roadmap

Planned improvements:

- [ ] Custom architectural rules.
- [ ] YAML configuration file.
- [ ] Support for custom layer names.
- [ ] JSON report output.
- [ ] Markdown report generation.
- [ ] Improved package and layer detection.
- [ ] CI/CD integration.
- [ ] AI-powered architecture explanations and refactoring suggestions.

---

## 🤝 Contributing

Contributions, issues, and suggestions are welcome.

If you find a bug or have an idea for improvement, feel free to open an issue or submit a pull request.

---

## 📄 License

This project is licensed under the MIT License.

---

**Built with Go ❤️ by [@pabloesdev1](https://github.com/pabloesdev1)**