package domain

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Every text given to T or Errorf anywhere in the module needs an English
// version with the same verbs.
func TestEveryTextIsTranslated(t *testing.T) {
	found := 0
	err := filepath.WalkDir("../../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, arg := "", 0
			switch f := call.Fun.(type) {
			case *ast.SelectorExpr:
				name = f.Sel.Name
				if x, ok := f.X.(*ast.Ident); ok && x.Name == "fmt" {
					return true
				}
			case *ast.Ident:
				name = f.Name
			}
			if name == "Errorf" {
				arg = 1
			} else if name != "T" {
				return true
			}
			if len(call.Args) <= arg {
				return true
			}
			if lit, ok := call.Args[arg].(*ast.BasicLit); ok {
				s, _ := strconv.Unquote(lit.Value)
				found++
				if catalog[s] == "" {
					t.Errorf("%s: no English for %q", fset.Position(lit.Pos()), s)
				}
			}
			return true
		})
		return nil
	})
	if err != nil || found < 80 {
		t.Fatalf("%v, only %d texts found", err, found)
	}
	verbs := regexp.MustCompile(`%[a-z]`)
	for id, en := range catalog {
		if a, b := verbs.FindAllString(id, -1), verbs.FindAllString(en, -1); !slices.Equal(a, b) {
			t.Errorf("%q and %q have different verbs", id, en)
		}
	}
	for _, c := range slices.Concat(ExpenseCategories, IncomeCategories) {
		if categoryNames[c] == "" || CanonicalCategory(English.Category(c)) != c {
			t.Errorf("category %q", c)
		}
	}
}

func TestErrorIn(t *testing.T) {
	err := Errorf(ErrNotFound, "%s tidak ditemukan", "buku").(*Error)
	if got := fmt.Sprint(err.In(English), "|", err.In(Indonesian)); got != "book not found|buku tidak ditemukan" {
		t.Fatal(got)
	}
}
