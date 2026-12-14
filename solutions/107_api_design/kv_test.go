package kv

import (
	"reflect"
	"strings"
	"testing"
)

func TestNewReturnsConcreteStore(t *testing.T) {
	var s *Store = New() // callers want the concrete type
	s.Set("lang", "go")
	if v, ok := s.Get("lang"); !ok || v != "go" {
		t.Errorf("Get(%q) = %q, %v; want %q, true", "lang", v, ok, "go")
	}
}

func TestNoExportedFields(t *testing.T) {
	typ := reflect.TypeFor[Store]()
	for i := range typ.NumField() {
		if f := typ.Field(i); f.IsExported() {
			t.Errorf("Store has the exported field %s: callers can reach in and bypass your methods", f.Name)
		}
	}
}

func TestLoadAcceptsAnyReader(t *testing.T) {
	s := New()
	input := strings.NewReader("name = gopher\n\ncolor=blue\n")
	if err := s.Load(input); err != nil {
		t.Fatalf("Load: unexpected error %v", err)
	}
	if s.Len() != 2 {
		t.Errorf("after Load, Len() = %d, want 2", s.Len())
	}
	if v, _ := s.Get("name"); v != "gopher" {
		t.Errorf("Get(%q) = %q, want %q", "name", v, "gopher")
	}

	err := New().Load(strings.NewReader("ok=1\nbroken\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("Load with a bad second line: err = %v, want an error mentioning %q", err, "line 2")
	}
}
