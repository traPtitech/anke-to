package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestDomainDependsOnlyOnStandardLibrary(t *testing.T) {
	t.Parallel()
	checkImports(t, "domain", "domain")
}

func TestUsecaseDependsOnlyOnDomainAndStandardLibrary(t *testing.T) {
	t.Parallel()
	checkImports(t, "usecase", "domain", "usecase")
}

func checkImports(t *testing.T, dir string, allowed ...string) {
	t.Helper()
	const module = "github.com/traPtitech/anke-to/"
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range f.Imports {
			imp, _ := strconv.Unquote(spec.Path.Value)
			root, _, _ := strings.Cut(imp, "/")
			if strings.Contains(root, ".") {
				pkg, _, _ := strings.Cut(strings.TrimPrefix(imp, module), "/")
				if !slices.Contains(allowed, pkg) {
					t.Errorf("%s imports %q (allowed packages: %v)", path, imp, allowed)
				}
			} else if strings.HasPrefix(imp+"/", "net/http/") || strings.HasPrefix(imp+"/", "database/sql/") {
				t.Errorf("%s imports %q", path, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
