//go:build mage

// Package main holds the mage targets. The ci targets come from project-standards.
// Run `mage -l` to list them, and `mage ci:fix && mage ci:check` before you
// call work done.
package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	// mage:import ci
	"github.com/dmikalova/project-standards/ci"
	"github.com/magefile/mage/sh"
)

// templDirs hold the .templ files. Their generated _templ.go files are
// committed, so `go build` works without the templ CLI.
var templDirs = []string{"facets", "icons", "layout", "legal", "peek"}

func init() {
	ci.ExtraBuilds = append(ci.ExtraBuilds, templCurrent)
}

// Templ makes the Go code for the .templ files again, then runs ci:fix so
// the generated files are in the format of the gate. Commit the result.
func Templ() error {
	for _, dir := range templDirs {
		if err := sh.RunV("go", "tool", "templ", "generate", "-path", dir); err != nil {
			return err
		}
	}

	return ci.Fix()
}

// templCurrent fails when a .templ file changed without `mage templ`. It
// generates each file to stdout and compares it with the committed file. The
// formatters of the gate regroup the imports, so the comparison ignores the
// import layout and compares the import set and the rest of the code.
func templCurrent(context.Context) error {
	var stale []string

	for _, dir := range templDirs {
		sources, err := filepath.Glob(filepath.Join(dir, "*.templ"))
		if err != nil {
			return err
		}

		for _, src := range sources {
			ok, err := templFresh(dir, src)
			if err != nil {
				return err
			}

			if !ok {
				stale = append(stale, strings.TrimSuffix(src, ".templ")+"_templ.go")
			}
		}
	}

	if len(stale) > 0 {
		return fmt.Errorf(
			"generated templ code is stale (run mage templ): %s",
			strings.Join(stale, ", "),
		)
	}

	return nil
}

// templFresh reports whether the committed _templ.go file of src is the
// code that templ generates now.
func templFresh(dir, src string) (bool, error) {
	// Run from dir: templ writes the path it was given into the generated
	// error messages, and `generate -path` uses the bare name.
	cmd := exec.Command("go", "tool", "templ", "generate", "-stdout", "-f", filepath.Base(src))
	cmd.Dir = dir

	fresh, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("generate %s: %w", src, err)
	}

	target := strings.TrimSuffix(src, ".templ") + "_templ.go"

	committed, err := os.ReadFile(target)
	if err != nil {
		return false, fmt.Errorf("%s has no generated file (run mage templ): %w", src, err)
	}

	same, err := sameCode(fresh, committed)
	if err != nil {
		return false, fmt.Errorf("compare %s: %w", target, err)
	}

	return same, nil
}

// sameCode reports whether two Go files have the same imports and the same
// code once both are formatted.
func sameCode(a, b []byte) (bool, error) {
	ia, ca, err := split(a)
	if err != nil {
		return false, err
	}

	ib, cb, err := split(b)
	if err != nil {
		return false, err
	}

	return slices.Equal(ia, ib) && slices.Equal(tokens(ca), tokens(cb)), nil
}

// tokens lists the tokens of the code, without what line wrapping changes:
// newlines and the trailing comma before a closing bracket.
func tokens(src []byte) []string {
	fset := token.NewFileSet()

	var s scanner.Scanner

	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)

	var out []string

	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}

		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}

		closing := tok == token.RPAREN || tok == token.RBRACE || tok == token.RBRACK
		if closing && len(out) > 0 && out[len(out)-1] == token.COMMA.String() {
			out = out[:len(out)-1]
		}

		out = append(out, tok.String()+lit)
	}
}

// split returns the sorted import specs of a file and its formatted code
// without the import declarations or comments.
func split(src []byte) ([]string, []byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil, err
	}

	var imports []string

	for _, spec := range f.Imports {
		name := ""
		if spec.Name != nil {
			name = spec.Name.Name + " "
		}

		imports = append(imports, name+spec.Path.Value)
	}

	slices.Sort(imports)

	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		g, ok := d.(*ast.GenDecl)

		return ok && g.Tok == token.IMPORT
	})
	f.Imports = nil

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, nil, err
	}

	return imports, buf.Bytes(), nil
}
