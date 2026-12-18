
package main

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
)

type Package struct {
	ImportPath string
	Dir        string
	GoFiles    []string
}

type Violation struct {
	File         string
	Line         int
	Layer        string
	Dependency   string
	ImportedPath string
}

type Layer string

const (
	Domain         Layer = "domain"
	Application    Layer = "application"
	Infrastructure Layer = "infrastructure"
	Presentation   Layer = "presentation"
	Cmd            Layer = "cmd"
)

var allowed = map[Layer][]Layer{
	Domain:         {},
	Application:    {Domain},
	Infrastructure: {Domain, Application},
	Presentation:   {Domain, Application},
	Cmd:            {Domain, Application, Infrastructure, Presentation},
}

func detectLayer(importPath string) Layer {
	parts := strings.Split(importPath, "/")

	for _, part := range parts {
		switch Layer(part) {
		case Domain:
			return Domain
		case Application:
			return Application
		case Infrastructure:
			return Infrastructure
		case Presentation:
			return Presentation
		case Cmd:
			return Cmd
		}
	}

	return ""
}

func canImport(from, to Layer) bool {
	if from == "" || to == "" {
		return true
	}

	if from == to || from == Cmd {
		return true
	}

	for _, layer := range allowed[from] {
		if layer == to {
			return true
		}
	}

	return false
}

func getPackages() ([]Package, error) {
	cmd := exec.Command(
		"go",
		"list",
		"-json",
		"./...",
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("cannot execute go list: %w", err)
	}

	decoder := json.NewDecoder(strings.NewReader(string(output)))

	var packages []Package

	for {
		var pkg Package

		if err := decoder.Decode(&pkg); err != nil {
			break
		}

		packages = append(packages, pkg)
	}

	return packages, nil
}

func analyze(pkg Package) ([]Violation, error) {
	layer := detectLayer(pkg.ImportPath)

	if layer == "" {
		return nil, nil
	}

	var violations []Violation

	fset := token.NewFileSet()

	for _, filename := range pkg.GoFiles {
		file, err := parser.ParseFile(
			fset,
			path.Join(pkg.Dir, filename),
			nil,
			parser.ImportsOnly,
		)

		if err != nil {
			return nil, err
		}

		for _, imp := range file.Imports {
			importedPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}

			dependency := detectLayer(importedPath)

			if dependency == "" {
				continue
			}

			if !canImport(layer, dependency) {
				position := fset.Position(imp.Pos())

				violations = append(violations, Violation{
					File:         position.Filename,
					Line:         position.Line,
					Layer:        string(layer),
					Dependency:   string(dependency),
					ImportedPath: importedPath,
				})
			}
		}
	}

	return violations, nil
}

func main() {
	packages, err := getPackages()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	fmt.Println("\nAnalyzing architecture...\n")

	var violations []Violation

	for _, pkg := range packages {
		results, err := analyze(pkg)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

		violations = append(violations, results...)
	}

	if len(violations) == 0 {
		fmt.Println("PASS: No architecture violations found.")
		return
	}

	for _, violation := range violations {
		fmt.Printf(
			"FAIL: %s:%d\n",
			violation.File,
			violation.Line,
		)

		fmt.Printf(
			"  %s cannot import %s\n",
			violation.Layer,
			violation.Dependency,
		)

		fmt.Printf(
			"  Import: %s\n\n",
			violation.ImportedPath,
		)
	}

	fmt.Printf(
		"Found %d architecture violation(s).\n",
		len(violations),
	)

	os.Exit(1)
}
