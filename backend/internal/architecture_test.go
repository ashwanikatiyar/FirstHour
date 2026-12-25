package internal_test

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

const modulePrefix = "github.com/ashwanikatiyar/FirstHour/backend/internal/"

// allowedImports lists what each layer may import from this project. The rule
// is that dependencies point inward: a layer missing from a list is forbidden.
// Packages under "shared" and "constants" are open to every layer but domain.
var allowedImports = map[string][]string{
	"domain":      {},
	"constants":   {},
	"shared":      {"constants"},
	"config":      {"constants", "domain"},
	"dto":         {},
	"mapper":      {"dto", "domain", "event"},
	"middleware":  {"mapper"},
	"handler":     {"dto", "mapper", "service", "domain", "event"},
	"route":       {"handler", "middleware"},
	"event":       {"domain"},
	"prompt":      {"domain"},
	"drill":       {"domain"},
	"session":     {"domain", "event"},
	"service":     {"domain", "event"},
	"repository":  {"domain", "service", "event", "mapper"},
	"integration": {"domain", "session", "service", "dto", "prompt"},
}

// assemblers connect the layers, so they may import all of them.
var assemblers = []string{"app", "engine", "simulation", "evaluation"}

func TestLayersOnlyImportInward(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		layer := layerOf(filepath.ToSlash(path))
		if slices.Contains(assemblers, layer) {
			return nil
		}
		allowed, known := allowedImports[layer]
		if !known {
			t.Errorf("%s: layer %q has no import rule; add one to allowedImports", path, layer)
			return nil
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			target, ours := strings.CutPrefix(imported, modulePrefix)
			if !ours {
				continue
			}
			target = layerOf(target)
			open := layer != "domain" && (target == "shared" || target == "constants")
			if target != layer && !open && !slices.Contains(allowed, target) {
				t.Errorf("%s: layer %q must not import %q", path, layer, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func layerOf(path string) string {
	layer, _, _ := strings.Cut(path, "/")
	return layer
}
