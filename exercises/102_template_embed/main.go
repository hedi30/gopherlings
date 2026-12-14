// Two tools for shipping text with your program:
//
// 1. embed bakes files into the binary at compile time (like Rust's
//    include_str! or Zig's @embedFile):
//
//	import _ "embed"
//
//	//go:embed hello.txt
//	var hello string          // or []byte, or embed.FS for whole directories
//
//    The directive is a comment, and it must be written exactly
//    `//go:embed` - no space after the slashes, or it is just a comment and
//    the variable stays empty.
//
// 2. text/template fills in text from data:
//
//	{{.Name}}                     a field (or a method!) of the current value
//	{{range .Items}}...{{end}}    loop; inside, . is the current element
//	{{if .Ok}}yes{{end}}          condition
//	{{.Name | printf "%q"}}       pipe into a function
//	{{- / -}}                     trim the whitespace before / after
//
//    Templates use reflection, so they can only see EXPORTED fields.
//    Custom functions go in a template.FuncMap, and they must be added with
//    .Funcs(...) BEFORE .Parse(...) - the parser has to know them.
//    (For HTML, use html/template: same API, with automatic escaping.)
//
// report.tmpl is correct. Fix main.go so the report renders.

package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"text/template"
)

// go:embed report.tmpl
var reportTmpl string

// Asset is one downloadable file.
type Asset struct {
	Name      string
	Downloads int
	Latest    bool
}

// Report is the data the template renders.
type Report struct {
	Project string
	assets  []Asset
}

// Total is callable from the template as {{.Total}}.
func (r Report) Total() int {
	sum := 0
	for _, a := range r.assets {
		sum += a.Downloads
	}
	return sum
}

func main() {
	tmpl := template.Must(template.New("report").Parse(reportTmpl))
	tmpl.Funcs(template.FuncMap{"upper": strings.ToUpper})

	r := Report{
		Project: "gopherlings",
		assets: []Asset{
			{Name: "linux-amd64.tar.gz", Downloads: 120, Latest: true},
			{Name: "darwin-arm64.tar.gz", Downloads: 80},
			{Name: "windows-amd64.zip", Downloads: 15},
		},
	}
	if err := tmpl.Execute(os.Stdout, r); err != nil {
		fmt.Println("\ntemplate error:", err)
	}
}
