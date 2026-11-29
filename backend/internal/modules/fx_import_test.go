package modules_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Business layers must stay Fx-free; only modules/*/fx may import go.uber.org/fx.
func TestBusinessLayersDoNotImportFx(t *testing.T) {
	t.Parallel()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	root := filepath.Dir(thisFile)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "fx", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		rel, _ := filepath.Rel(root, path)
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if importPath == "go.uber.org/fx" || strings.HasPrefix(importPath, "go.uber.org/fx/") {
				t.Errorf("%s imports %s", filepath.ToSlash(rel), importPath)
			}
			if strings.Contains(importPath, "/modules/") && strings.HasSuffix(importPath, "/fx") {
				t.Errorf("%s imports composition package %s", filepath.ToSlash(rel), importPath)
			}
		}
		return nil
	})
	require.NoError(t, err)
}
