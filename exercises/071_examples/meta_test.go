package plural_test

// This file checks your examples. Don't edit it.
// It parses the test files and asks go/doc which examples it finds - the
// same code pkg.go.dev uses.

import (
	"go/doc"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestExamplesExist(t *testing.T) {
	paths, _ := filepath.Glob("*_test.go")
	fset := token.NewFileSet()
	var examples []*doc.Example
	for _, p := range paths {
		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		examples = append(examples, doc.Examples(f)...)
	}
	for _, need := range []struct {
		fn       string
		minLines int
	}{{"Plural", 1}, {"List", 3}} {
		found := false
		for _, ex := range examples {
			if ex.Name != need.fn && !strings.HasPrefix(ex.Name, need.fn+"_") {
				continue
			}
			lines := strings.Count(strings.TrimSpace(ex.Output), "\n") + 1
			if ex.Output != "" && lines >= need.minLines {
				found = true
			}
		}
		if !found {
			t.Errorf("no Example%s with an // Output: comment of at least %d line(s)", need.fn, need.minLines)
		}
	}
}
