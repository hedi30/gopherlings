package store

import "testing"

func TestGet(t *testing.T) {
	s := Store{"lang": "go"}
	if v, err := s.Get("lang"); v != "go" || err != nil {
		t.Errorf("Get(lang) = %q, %v; want \"go\", nil", v, err)
	}
	if _, err := s.Get("rust"); err != ErrNotFound {
		t.Errorf("Get(rust) error = %v, want ErrNotFound (the very same value)", err)
	}
	if _, err := s.Get(""); err != ErrEmptyKey {
		t.Errorf("Get(\"\") error = %v, want ErrEmptyKey", err)
	}
	if ErrNotFound.Error() != "store: not found" || ErrEmptyKey.Error() != "store: empty key" {
		t.Errorf("messages = %q, %q; want \"store: not found\", \"store: empty key\"", ErrNotFound, ErrEmptyKey)
	}
}

func TestGetOr(t *testing.T) {
	s := Store{"lang": "go"}
	if v, err := GetOr(s, "editor", "vim"); v != "vim" || err != nil {
		t.Errorf("GetOr(editor, vim) = %q, %v; want \"vim\", nil", v, err)
	}
	if v, err := GetOr(s, "lang", "x"); v != "go" || err != nil {
		t.Errorf("GetOr(lang, x) = %q, %v; want \"go\", nil", v, err)
	}
	if _, err := GetOr(s, "", "x"); err != ErrEmptyKey {
		t.Errorf("GetOr(\"\", x) error = %v, want ErrEmptyKey", err)
	}
}
