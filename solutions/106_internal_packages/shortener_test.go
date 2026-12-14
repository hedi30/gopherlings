package shortener

import "testing"

func TestShortener(t *testing.T) {
	s := New()
	urls := []string{"https://go.dev", "https://pkg.go.dev", "https://go.dev/blog"}
	wantCodes := []string{"g8", "g9", "ga"}
	for i, u := range urls {
		if got := s.Shorten(u); got != wantCodes[i] {
			t.Errorf("Shorten(%q) = %q, want %q", u, got, wantCodes[i])
		}
	}
	for i, code := range wantCodes {
		if got, ok := s.Resolve(code); !ok || got != urls[i] {
			t.Errorf("Resolve(%q) = %q, %v; want %q, true", code, got, ok, urls[i])
		}
	}
	if got, ok := s.Resolve("nope"); ok {
		t.Errorf("Resolve(%q) = %q, true; want false", "nope", got)
	}
}

func TestManyCodesAreUnique(t *testing.T) {
	s := New()
	seen := map[string]bool{}
	for range 5000 {
		code := s.Shorten("https://example.com")
		if seen[code] {
			t.Fatalf("Shorten returned the code %q twice", code)
		}
		seen[code] = true
	}
	// The 5001st code is number 6000.
	if got, want := s.Shorten("https://go.dev"), "1yM"; got != want {
		t.Errorf("code for number 6000 = %q, want %q", got, want)
	}
}
