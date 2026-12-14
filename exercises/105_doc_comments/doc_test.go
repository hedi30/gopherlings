package shapes

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// loadDocs parses the non-test .go files of this package, like `go doc` does.
func loadDocs(t *testing.T) *doc.Package {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	p, err := doc.NewFromFiles(fset, files, "gopherlings/shapes")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// checkDoc checks that text is a doc comment starting with name.
// label says what is documented, e.g. "method Rect.Area".
func checkDoc(t *testing.T, label, name, text string, articles bool) {
	t.Helper()
	if strings.TrimSpace(text) == "" {
		t.Errorf("%s has no doc comment", label)
		return
	}
	ok := strings.HasPrefix(text, name+" ")
	if articles {
		ok = ok || strings.HasPrefix(text, "A "+name+" ") || strings.HasPrefix(text, "An "+name+" ")
	}
	if !ok {
		first, _, _ := strings.Cut(text, "\n")
		t.Errorf("doc comment of %s should start with %q, but it starts with %q", label, name+" ", first)
	}
}

func TestPackageDoc(t *testing.T) {
	p := loadDocs(t)
	if !strings.HasPrefix(p.Doc, "Package shapes ") {
		first, _, _ := strings.Cut(p.Doc, "\n")
		t.Errorf("package doc should start with %q, got %q", "Package shapes ", first)
	}
}

func TestEveryExportedNameIsDocumented(t *testing.T) {
	p := loadDocs(t)
	for _, f := range p.Funcs {
		checkDoc(t, "func "+f.Name, f.Name, f.Doc, false)
	}
	for _, typ := range p.Types {
		checkDoc(t, "type "+typ.Name, typ.Name, typ.Doc, true)
		for _, f := range typ.Funcs {
			checkDoc(t, "func "+f.Name, f.Name, f.Doc, false)
		}
		for _, m := range typ.Methods {
			checkDoc(t, "method "+typ.Name+"."+m.Name, m.Name, m.Doc, false)
		}
	}
	for _, v := range append(p.Consts, p.Vars...) {
		if strings.TrimSpace(v.Doc) == "" {
			t.Errorf("declaration of %v has no doc comment", v.Names)
		}
	}
}

// The docs are useless if the code is wrong, so check that too.
func TestShapes(t *testing.T) {
	if got := Total(NewSquare(2), Rect{W: 1, H: 3}); got != 7 {
		t.Errorf("Total(2x2 square, 1x3 rect) = %v, want 7", got)
	}
	if got := (Circle{R: 1}).Perimeter(); got < 6.28 || got > 6.29 {
		t.Errorf("Circle{R: 1}.Perimeter() = %v, want about 6.283", got)
	}
}
