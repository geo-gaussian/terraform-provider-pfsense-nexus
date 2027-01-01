package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEvidenceKeysAreSorted(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "evidence.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, item := range gen.Specs {
			spec := item.(*ast.ValueSpec)
			if len(spec.Names) != 1 || spec.Names[0].Name != "implemented" {
				continue
			}
			if len(spec.Values) != 1 {
				t.Fatal("implemented must have one map literal")
			}
			literal, ok := spec.Values[0].(*ast.CompositeLit)
			if !ok || len(literal.Elts) == 0 {
				t.Fatal("implemented must have a non-empty map literal")
			}
			previous := ""
			for _, entry := range literal.Elts {
				pair, ok := entry.(*ast.KeyValueExpr)
				if !ok {
					t.Fatal("evidence entry must have a key")
				}
				key, ok := pair.Key.(*ast.BasicLit)
				if !ok || key.Kind != token.STRING {
					t.Fatal("evidence key must be a string literal")
				}
				current, err := strconv.Unquote(key.Value)
				if err != nil {
					t.Fatal(err)
				}
				if previous != "" && current <= previous {
					t.Errorf("evidence key %q must follow %q alphabetically", current, previous)
				}
				previous = current
			}
			return
		}
	}
	t.Fatal("implemented evidence map not found")
}

func TestWriteAcceptanceCoverage(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("custom.go", []byte("package example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw := "mode: set\n" + module + "custom.go:1.1,2.1 3 1\n" + module + "custom.go:2.1,3.1 2 0\n"
	if err := os.WriteFile("raw.out", []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeAcceptanceCoverage("raw.out", "report"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("report", "badges", "acceptance.json"))
	if err != nil {
		t.Fatal(err)
	}
	var result badge
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Label != "Quality Assurance" || result.Message != "60.00%" || result.Color != "orange" {
		t.Fatalf("unexpected acceptance badge: %+v", result)
	}
	profile, err := os.ReadFile(filepath.Join("report", "acceptance.out"))
	if err != nil || string(profile) != raw {
		t.Fatalf("unexpected acceptance profile: %q, %v", profile, err)
	}
	if err := os.WriteFile("empty.out", []byte("mode: set\n"+module+"custom.go:1.1,2.1 3 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeAcceptanceCoverage("empty.out", "empty"); err == nil {
		t.Fatal("accepted a profile without covered statements")
	}
	if err := writeAcceptanceCoverage("missing.out", "missing"); err == nil {
		t.Fatal("accepted a missing profile")
	}
}

func TestWriteCoverageBadgeLabels(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := writeCoverageBadges(dir, 3, 4, len(implemented)*2); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]badge{
		"unit.json":       {SchemaVersion: 1, Label: "Continuous Integration", Message: "75.00%", Color: "yellow"},
		"api.json":        {SchemaVersion: 1, Label: "Implementation", Message: "50.00%", Color: "orange"},
		"acceptance.json": {SchemaVersion: 1, Label: "Quality Assurance", Message: "unavailable", Color: "lightgrey"},
	} {
		data, err := os.ReadFile(filepath.Join(dir, "badges", name))
		if err != nil {
			t.Fatal(err)
		}
		var got badge
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

func TestCoverageBadgeBoundaries(t *testing.T) {
	tests := []struct {
		covered int64
		total   int64
		color   string
		message string
	}{
		{0, 0, "lightgrey", "unavailable"},
		{4999, 10000, "red", "49.99%"},
		{5000, 10000, "orange", "50.00%"},
		{6999, 10000, "orange", "69.99%"},
		{7000, 10000, "yellow", "70.00%"},
		{7999, 10000, "yellow", "79.99%"},
		{8000, 10000, "yellowgreen", "80.00%"},
		{9499, 10000, "yellowgreen", "94.99%"},
		{949999, 1000000, "yellowgreen", "94.99%"},
		{9500, 10000, "brightgreen", "95.00%"},
		{9223372036854775807, 9223372036854775807, "brightgreen", "100.00%"},
	}
	for _, tt := range tests {
		b, err := coverageBadge("test", tt.covered, tt.total)
		if err != nil || b.Color != tt.color || b.Message != tt.message {
			t.Errorf("%d/%d: got %+v, %v", tt.covered, tt.total, b, err)
		}
	}
	if _, err := coverageBadge("test", 2, 1); err == nil {
		t.Fatal("accepted invalid coverage")
	}
}

func TestInventoryIncludesOnlyDocumentedOperations(t *testing.T) {
	spec := []byte(
		"paths:\n  /a:\n    parameters: []\n    get:\n      operationId: A\n" +
			"    post: {}\n  /b:\n    delete:\n      operationId: B\n",
	)
	mappings := map[string]evidence{"A": {Method: "GET", Path: "/a"}}
	ops, err := inventory(spec, mappings)
	if err != nil || len(ops) != 3 || !ops[0].Supported || ops[1].Supported {
		t.Fatalf("unexpected inventory: %+v, %v", ops, err)
	}
	mappings["A"] = evidence{Method: "PUT", Path: "/a"}
	if _, err := inventory(spec, mappings); err == nil {
		t.Fatal("accepted wrong method")
	}
	mappings["A"] = evidence{Method: "GET", Path: "/missing"}
	if _, err := inventory(spec, mappings); err == nil {
		t.Fatal("accepted wrong path")
	}
	if _, err := inventory([]byte("paths:\n  /a:\n    $ref: '#/other'\n"), nil); err == nil {
		t.Fatal("accepted unresolved path reference")
	}
	duplicate := []byte("paths:\n  /a:\n    get: {operationId: A}\n    post: {operationId: A}\n")
	if _, err := inventory(duplicate, nil); err == nil {
		t.Fatal("accepted duplicate operation ID")
	}
}

func TestFilterProfile(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, content := range map[string]string{
		"custom.go":    "package example\n",
		"generated.go": "// Code generated by test DO NOT EDIT.\npackage example\n",
	} {
		if err := os.WriteFile(filepath.FromSlash(name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	profile := "mode: atomic\n" +
		module + "custom.go:1.1,2.1 3 1\n" +
		module + "custom.go:2.1,3.1 2 0\n" +
		module + "custom.go:3.1,4.1 0 1\n" +
		module + "generated.go:1.1,2.1 20 1\n" +
		module + "tools/coverage/main.go:1.1,2.1 30 1\n"
	result, covered, total, err := filterProfile([]byte(profile))
	if err != nil || covered != 3 || total != 5 || strings.Contains(string(result), "generated.go") ||
		strings.Contains(string(result), "tools/coverage") ||
		strings.Contains(string(result), "3.1,4.1") {
		t.Fatalf("unexpected filtered profile: %q, %d/%d, %v", result, covered, total, err)
	}
	if _, _, _, err := filterProfile([]byte("mode: atomic\n" + module + "custom.go:1.1,2.1 invalid 1\n")); err == nil {
		t.Fatal("accepted malformed profile")
	}
}

func TestRequireFullCoverage(t *testing.T) {
	if err := requireFullCoverage(5, 5); err != nil {
		t.Fatalf("accepted full coverage: %v", err)
	}
	if err := requireFullCoverage(4, 5); err == nil {
		t.Fatal("accepted incomplete coverage")
	}
	if err := requireFullCoverage(0, 0); err == nil {
		t.Fatal("accepted empty coverage")
	}
}
