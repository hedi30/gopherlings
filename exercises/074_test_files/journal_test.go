package journal

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

func TestSummaryGolden(t *testing.T) {
	got := Summary([]string{"woke up", "wrote Go", "slept"})
	golden := filepath.Join("testdata", "summary.golden")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("Summary() does not match %s (rerun with -update if the change is intended)\n--- got:\n%s--- want:\n%s",
			golden, got, want)
	}
}

// newJournal opens an empty journal for a test and returns it with its path.
func newJournal(t *testing.T) (*Journal, string) {
	t.Helper()
	dir := "out" // TODO: never write into the source tree
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "journal.log")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// TODO: make sure j is closed when the test is over
	return j, path
}

func TestJournalAppends(t *testing.T) {
	j, path := newJournal(t)
	for _, e := range []string{"first", "second"} {
		if err := j.Add(e); err != nil {
			t.Fatalf("Add(%q): %v", e, err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "first\nsecond\n"; got != want {
		t.Errorf("journal file contains %q, want %q", got, want)
	}
}

func TestJournalStartsEmpty(t *testing.T) {
	_, path := newJournal(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Errorf("a new journal already contains %q, want it empty", data)
	}
}
