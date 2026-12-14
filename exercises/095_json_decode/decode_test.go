package jsondecode

import (
	"strings"
	"testing"
)

const releaseJSON = `{
  "tag_name": "v1.2.0",
  "draft": false,
  "author": {"login": "gopher"},
  "assets": [
    {"name": "app-linux.tar.gz", "download_count": 120, "size": 1024},
    {"name": "app-darwin.tar.gz", "download_count": 80}
  ]
}`

func TestParseRelease(t *testing.T) {
	r, err := ParseRelease([]byte(releaseJSON))
	if err != nil {
		t.Fatalf("ParseRelease: unexpected error %v", err)
	}
	if r.Tag != "v1.2.0" {
		t.Errorf("Tag = %q, want %q", r.Tag, "v1.2.0")
	}
	if len(r.Assets) != 2 {
		t.Fatalf("got %d assets, want 2", len(r.Assets))
	}
	want := []Asset{{"app-linux.tar.gz", 120}, {"app-darwin.tar.gz", 80}}
	for i, a := range r.Assets {
		if a != want[i] {
			t.Errorf("Assets[%d] = %+v, want %+v", i, a, want[i])
		}
	}
}

func TestStarCount(t *testing.T) {
	n, err := StarCount([]byte(`{"name": "go", "stargazers_count": 125000, "owner": {"login": "golang"}}`))
	if err != nil || n != 125000 {
		t.Errorf("StarCount = %d, %v; want 125000, nil", n, err)
	}
	if _, err := StarCount([]byte(`{"name": "go"}`)); err == nil {
		t.Errorf("StarCount without stargazers_count: want an error, got nil")
	}
	if _, err := StarCount([]byte(`{"stargazers_count": "lots"}`)); err == nil {
		t.Errorf("StarCount with a string count: want an error, got nil")
	}
}

func TestSumAmounts(t *testing.T) {
	stream := `{"user": "ada", "amount": 30}
{"user": "rob", "amount": 12}
{"user": "ken", "amount": 100}
`
	total, err := SumAmounts(strings.NewReader(stream))
	if err != nil || total != 142 {
		t.Errorf("SumAmounts(3 events) = %d, %v; want 142, nil", total, err)
	}

	total, err = SumAmounts(strings.NewReader(""))
	if err != nil || total != 0 {
		t.Errorf("SumAmounts(empty stream) = %d, %v; want 0, nil", total, err)
	}

	typo := `{"user": "ada", "amount": 30}
{"user": "rob", "ammount": 12}`
	if _, err := SumAmounts(strings.NewReader(typo)); err == nil {
		t.Errorf("SumAmounts with an unknown key %q: want an error, got nil", "ammount")
	}

	if _, err := SumAmounts(strings.NewReader(`{"user": "ada", "amount": 3`)); err == nil {
		t.Errorf("SumAmounts with a truncated object: want an error, got nil")
	}
}
