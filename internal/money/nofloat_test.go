package money_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// floatUses lists the floating-point types, literals and conversions in src.
func floatUses(t *testing.T, name string, src any) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	banned := []string{"float32", "float64", "ParseFloat", "FormatFloat", "Float", "Float64", "InexactFloat64"}
	var uses []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if slices.Contains(banned, n.Name) {
				uses = append(uses, fset.Position(n.Pos()).String()+" "+n.Name)
			}
		case *ast.BasicLit:
			if n.Kind == token.FLOAT {
				uses = append(uses, fset.Position(n.Pos()).String()+" "+n.Value)
			}
		}
		return true
	})
	return uses
}

func TestAmountCodeUsesNoFloatingPoint(t *testing.T) {
	for _, dir := range []string{".", "../payment", "../httpapi"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no Go files in %s (error: %v)", dir, err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			for _, use := range floatUses(t, name, nil) {
				t.Errorf("floating point in amount code: %s", use)
			}
		}
	}
}

func TestFloatUsesFindsFloatingPoint(t *testing.T) {
	src := `package p
import "strconv"
var a float64
var b = 1.5
var c, _ = strconv.ParseFloat("1", 64)`

	if got := floatUses(t, "sample.go", src); len(got) != 3 {
		t.Errorf("floatUses() = %v, want 3 uses", got)
	}
}
