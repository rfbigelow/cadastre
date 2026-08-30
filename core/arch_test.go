package core_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Core must import only the standard library: no GCP clients, no database
// drivers, no frameworks. Dependencies point inward (design D1). This is the
// depguard-equivalent check from task 1.2.
func TestCoreImportsOnlyStdlib(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(".", e.Name()), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			// A dot in the first path segment marks a non-stdlib import;
			// database/sql is stdlib but still storage machinery, which
			// belongs behind the persistence port.
			first := strings.SplitN(path, "/", 2)[0]
			if strings.Contains(first, ".") || path == "database/sql" {
				t.Errorf("%s imports %q: core may import only the (non-storage) standard library", e.Name(), path)
			}
		}
	}
}
