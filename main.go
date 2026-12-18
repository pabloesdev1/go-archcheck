package main

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

const version = "0.1.0"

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

var (
	green  = color.New(color.FgGreen, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
	yellow = color.New(color.FgYellow, color.Bold)
	cyan   = color.New(color.FgCyan, color.Bold)
	gray   = color.New(color.FgHiBlack)
	white  = color.New(color.FgWhite, color.Bold)
)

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
	cmd := exec.Command("go", "list", "-json", "./...")

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("cannot discover Go packages: %w", err)
	}

	decoder := json.NewDecoder(strings.NewReader(string(output)))

	var packages []Package

	for {
		var pkg Package

		err := decoder.Decode(&pkg)

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("cannot decode package information: %w", err)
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
		fullPath := filepath.Join(pkg.Dir, filename)

		file, err := parser.ParseFile(
			fset,
			fullPath,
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

				displayPath, err := filepath.Rel(".", position.Filename)
				if err == nil {
					position.Filename = displayPath
				}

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

func printHeader() {
	fmt.Println()
	cyan.Printf("  go-archcheck")
	gray.Printf(" v%s\n\n", version)

	white.Println("  Analyzing project architecture...")
	fmt.Println()
}

func printLayerStatus(layers map[Layer]bool, violations []Violation) {
	layerOrder := []Layer{
		Domain,
		Application,
		Infrastructure,
		Presentation,
	}

	failed := make(map[Layer]bool)

	for _, v := range violations {
		failed[Layer(v.Layer)] = true
	}

	for _, layer := range layerOrder {
		if !layers[layer] {
			continue
		}

		if failed[layer] {
			red.Printf("  ✗ ")
		} else {
			green.Printf("  ✓ ")
		}

		fmt.Println(string(layer))
	}

	fmt.Println()
}

func printViolations(violations []Violation) {
	red.Println("  ARCHITECTURE VIOLATIONS")
	fmt.Println()

	for i, v := range violations {
		red.Printf("  ✗ [ARCH-%03d] Forbidden dependency\n", i+1)

		gray.Println()
		fmt.Printf("    File: %s:%d\n\n", v.File, v.Line)

		fmt.Printf("    From: ")
		yellow.Println(v.Layer)

		fmt.Printf("    To:   ")
		red.Println(v.Dependency)

		fmt.Println()
		fmt.Println("    Import:")
		gray.Printf("    %s\n\n", v.ImportedPath)

		fmt.Println("    Reason:")
		fmt.Printf(
			"    %s must not depend on %s.\n\n",
			v.Layer,
			v.Dependency,
		)

		fmt.Println("    Suggestion:")
		fmt.Println("    Define an interface in an inner layer")
		fmt.Println("    and implement it in the outer layer.")

		fmt.Println()
	}
}

func printSummary(count int) {
	fmt.Println("  " + strings.Repeat("─", 46))

	if count == 0 {
		green.Println("  ✓ Architecture validation successful!")
		fmt.Println("  No dependency violations detected.")
	} else {
		red.Println("  ✗ Architecture validation failed")

		if count == 1 {
			red.Println("  1 violation detected")
		} else {
			red.Printf("  %d violations detected\n", count)
		}
	}

	fmt.Println("  " + strings.Repeat("─", 46))
	fmt.Println()
}

func main() {
	printHeader()

	packages, err := getPackages()
	if err != nil {
		red.Printf("  Error: %v\n", err)
		os.Exit(1)
	}

	var violations []Violation
	layers := make(map[Layer]bool)

	for _, pkg := range packages {
		layer := detectLayer(pkg.ImportPath)

		if layer != "" {
			layers[layer] = true
		}

		results, err := analyze(pkg)
		if err != nil {
			red.Printf("  Error analyzing package: %v\n", err)
			os.Exit(1)
		}

		violations = append(violations, results...)
	}

	printLayerStatus(layers, violations)

	if len(violations) > 0 {
		printViolations(violations)
	}

	printSummary(len(violations))

	if len(violations) > 0 {
		os.Exit(1)
	}
}
