package kv

import "testing"

// readOnly is a Getter backed by a fixed map. It has no Set method.
type readOnly map[string]string

func (r readOnly) Get(key string) (string, bool) { v, ok := r[key]; return v, ok }

// counter is a Setter that just counts writes.
type counter struct{ n int }

func (c *counter) Set(key, value string) { c.n++ }

func TestCopyKey(t *testing.T) {
	src := readOnly{"lang": "go"}
	dst := NewMemStore()
	if !CopyKey(dst, src, "lang") {
		t.Fatalf("CopyKey(lang) = false, want true")
	}
	if v, _ := dst.Get("lang"); v != "go" {
		t.Errorf("after CopyKey, dst.Get(lang) = %q, want %q", v, "go")
	}
	c := &counter{}
	if CopyKey(c, src, "missing") || c.n != 0 {
		t.Errorf("CopyKey(missing) = true or wrote to dst; want false and no write")
	}
}

func TestSwap(t *testing.T) {
	s := NewMemStore()
	s.Set("a", "1")
	s.Set("b", "2")
	var gs GetSetter = s
	if !Swap(gs, "a", "b") {
		t.Fatalf("Swap(a, b) = false, want true")
	}
	va, _ := s.Get("a")
	vb, _ := s.Get("b")
	if va != "2" || vb != "1" {
		t.Errorf("after Swap: a=%q b=%q, want a=\"2\" b=\"1\"", va, vb)
	}
	if Swap(gs, "a", "nope") {
		t.Errorf("Swap(a, nope) = true, want false")
	}
}
