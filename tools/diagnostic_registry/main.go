package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const registryPath = "docs/language-design/H60_DIAGNOSTIC_REGISTRY.json"

var diagnosticPattern = regexp.MustCompile(`^C1-[A-Z][0-9]{3}$`)

type sourceReference struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Constant string `json:"constant,omitempty"`
}

type diagnosticIdentity struct {
	Code       string            `json:"code"`
	Family     string            `json:"family"`
	References []sourceReference `json:"source_references"`
}

type diagnosticRegistry struct {
	SchemaVersion int                  `json:"schema_version"`
	Status        string               `json:"status"`
	SourceRoots   []string             `json:"source_roots"`
	Identities    []diagnosticIdentity `json:"identities"`
}

func diagnosticFamily(code string) string {
	switch code[3] {
	case 'L':
		return "lexical"
	case 'P':
		return "structural"
	case 'S':
		return "semantic"
	case 'R':
		return "runtime"
	default:
		return "unclassified"
	}
}

// Inventory source literals, not runtime emission or semantic equivalence.
// A valid-looking literal in production is recorded even if it is not emitted.
// Go syntax parsing excludes comments and distinguishes string literals.
func inventory(root string) (diagnosticRegistry, error) {
	result := diagnosticRegistry{
		SchemaVersion: 1,
		Status:        "candidate-source-identity-inventory",
		SourceRoots:   []string{"canonical", "compiler", "cli"},
		Identities:    []diagnosticIdentity{},
	}
	byCode := make(map[string][]sourceReference)
	for _, dir := range result.SourceRoots {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			constants := make(map[token.Pos]string)
			ast.Inspect(file, func(node ast.Node) bool {
				declaration, ok := node.(*ast.GenDecl)
				if !ok || declaration.Tok != token.CONST {
					return true
				}
				for _, spec := range declaration.Specs {
					value, ok := spec.(*ast.ValueSpec)
					if !ok || len(value.Names) != len(value.Values) {
						continue
					}
					for i, expression := range value.Values {
						if lit, ok := expression.(*ast.BasicLit); ok && lit.Kind == token.STRING {
							constants[lit.Pos()] = value.Names[i].Name
						}
					}
				}
				return true
			})
			ast.Inspect(file, func(node ast.Node) bool {
				lit, ok := node.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				code, err := strconv.Unquote(lit.Value)
				if err != nil || !diagnosticPattern.MatchString(code) {
					return true
				}
				pos := fset.PositionFor(lit.Pos(), false)
				byCode[code] = append(byCode[code], sourceReference{
					File: filepath.ToSlash(rel), Line: pos.Line, Column: pos.Column,
					Constant: constants[lit.Pos()],
				})
				return true
			})
			return nil
		})
		if err != nil {
			return result, err
		}
	}
	for code, refs := range byCode {
		sort.Slice(refs, func(i, j int) bool {
			a, b := refs[i], refs[j]
			if a.File != b.File {
				return a.File < b.File
			}
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			return a.Column < b.Column
		})
		result.Identities = append(result.Identities, diagnosticIdentity{
			Code: code, Family: diagnosticFamily(code), References: refs,
		})
	}
	sort.Slice(result.Identities, func(i, j int) bool {
		return result.Identities[i].Code < result.Identities[j].Code
	})
	if len(result.Identities) == 0 {
		return result, fmt.Errorf("no diagnostic identities found")
	}
	return result, nil
}

func registryBytes(root string) ([]byte, error) {
	registry, err := inventory(root)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func run(root string, check bool) error {
	data, err := registryBytes(root)
	if err != nil {
		return err
	}
	if !check {
		_, err = os.Stdout.Write(data)
		return err
	}
	existing, err := os.ReadFile(filepath.Join(root, registryPath))
	if err != nil {
		return err
	}
	if !bytes.Equal(existing, data) {
		return fmt.Errorf("diagnostic registry source drift; regenerate and review")
	}
	fmt.Println("DIAGNOSTIC_REGISTRY_SOURCE_MATCH")
	return nil
}

func main() {
	root := flag.String("root", ".", "repository root")
	check := flag.Bool("check", false, "verify committed registry without writing")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
