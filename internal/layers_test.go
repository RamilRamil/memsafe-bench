// Package internal_test checks constitution I: the direction of imports between layers.
package internal_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/RamilRamil/memsafe-bench/internal/"

// Each layer may import only the layers before it.
var layers = []string{"domain", "calc", "policy", "ports", "adapters", "app"}

// pureImports is everything outside the project that domain, calc and policy may use: no
// I/O, clock or randomness.
var pureImports = []string{
	"bytes", "cmp", "encoding/json", "errors", "fmt", "math", "regexp", "maps", "slices", "strconv",
	"strings", "unicode", "unicode/utf8", "golang.org/x/net/html",
}

func imports(t *testing.T, layer string) map[string][]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(layer, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string][]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		found[file] = nil
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			found[file] = append(found[file], path)
		}
	}
	if len(found) == 0 {
		t.Fatalf("layer %s has no files", layer)
	}
	return found
}

func TestLayersImportOnlyLowerLayers(t *testing.T) {
	for level, layer := range layers {
		for file, paths := range imports(t, layer) {
			for _, path := range paths {
				name, internal := strings.CutPrefix(path, module)
				if internal && !slices.Contains(layers[:level], name) {
					t.Errorf("%s imports %s", file, path)
				}
			}
		}
	}
}

func TestPureLayersHaveNoSideEffects(t *testing.T) {
	for _, layer := range []string{"domain", "calc", "policy"} {
		for file, paths := range imports(t, layer) {
			for _, path := range paths {
				if !strings.HasPrefix(path, module) && !slices.Contains(pureImports, path) {
					t.Errorf("%s imports %s", file, path)
				}
			}
		}
	}
}

func TestEveryInternalPackageHasALayer(t *testing.T) {
	files, err := filepath.Glob("*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !slices.Contains(layers, filepath.Dir(file)) {
			t.Errorf("%s is outside the known layers", file)
		}
	}
}
