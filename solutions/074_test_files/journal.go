// Tests that touch the filesystem need three tools:
//
//	dir := t.TempDir()   // a fresh empty directory, unique to this test,
//	                     // deleted automatically when the test ends
//
//	t.Cleanup(func() { db.Close() })  // run this when the test (and its
//	                                  // subtests) finish, last-in first-out
//
//	testdata/            // a directory the go tool ignores when building.
//	                     // Tests run with the package dir as working
//	                     // directory, so os.ReadFile("testdata/x") just works
//
// Why t.Cleanup instead of defer? A HELPER that opens something can't
// defer the close, because the defer would run when the helper returns,
// before the test has even used it. t.Cleanup ties it to the test instead.
//
// GOLDEN FILES: for big outputs (reports, generated code, rendered HTML),
// keep the expected output in testdata/name.golden, and give the test an
// -update flag that rewrites the file from the current output. When the
// output changes on purpose, you run
//
//	go test ./exercises/074_test_files -run TestSummaryGolden -update
//
// and then READ THE DIFF of the golden file before committing it. Many
// big projects do this, the Go compiler included.
//
// To do:
//   - The summary format was changed on purpose (Summary is right), but
//     testdata/summary.golden is stale. Regenerate it with -update.
//   - newJournal in journal_test.go writes into the source tree, and the
//     two tests share a file, so they trip over each other. It also never
//     closes the journal. TestMain in meta_test.go checks for leftovers and
//     leaks after the run.

package journal

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

var openJournals atomic.Int64

// OpenCount returns how many journals are currently open.
func OpenCount() int64 { return openJournals.Load() }

// Journal is an append-only log file.
type Journal struct {
	f *os.File
}

// Open opens (or creates) the journal at path for appending.
func Open(path string) (*Journal, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	openJournals.Add(1)
	return &Journal{f: f}, nil
}

// Add appends one entry as a line.
func (j *Journal) Add(entry string) error {
	if j.f == nil {
		return errors.New("journal: closed")
	}
	_, err := fmt.Fprintln(j.f, entry)
	return err
}

// Close closes the journal. Closing twice is harmless.
func (j *Journal) Close() error {
	if j.f == nil {
		return nil
	}
	openJournals.Add(-1)
	err := j.f.Close()
	j.f = nil
	return err
}

// Summary renders entries as a numbered report.
func Summary(entries []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "JOURNAL (%d entries)\n", len(entries))
	for i, e := range entries {
		fmt.Fprintf(&b, "%3d. %s\n", i+1, e)
	}
	return b.String()
}
