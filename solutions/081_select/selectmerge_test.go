package selectmerge

import (
	"slices"
	"testing"
	"time"
)

func produce(vals ...string) <-chan string {
	ch := make(chan string)
	go func() {
		for _, v := range vals {
			ch <- v
		}
		close(ch)
	}()
	return ch
}

// mergeWithin runs Merge but fails the test if it has not returned after a second.
func mergeWithin(t *testing.T, a, b <-chan string) []string {
	t.Helper()
	done := make(chan []string, 1)
	go func() { done <- Merge(a, b) }()
	select {
	case got := <-done:
		return got
	case <-time.After(time.Second):
		t.Fatal("Merge never returned: is it still selecting on a closed channel?")
		return nil
	}
}

func TestMerge(t *testing.T) {
	got := mergeWithin(t, produce("a1", "a2", "a3"), produce("b1", "b2"))
	slices.Sort(got) // arrival order depends on scheduling
	if want := []string{"a1", "a2", "a3", "b1", "b2"}; !slices.Equal(got, want) {
		t.Errorf("Merge returned (sorted) %q, want %q", got, want)
	}
}

func TestMergeOneSideEmpty(t *testing.T) {
	got := mergeWithin(t, produce(), produce("x", "y"))
	slices.Sort(got)
	if want := []string{"x", "y"}; !slices.Equal(got, want) {
		t.Errorf("Merge(empty, [x y]) returned %q, want %q", got, want)
	}
}

func TestMergeNil(t *testing.T) {
	if got := mergeWithin(t, nil, produce("only")); !slices.Equal(got, []string{"only"}) {
		t.Errorf("Merge(nil, [only]) returned %q, want [only]", got)
	}
	if got := mergeWithin(t, nil, nil); len(got) != 0 {
		t.Errorf("Merge(nil, nil) returned %q, want nothing", got)
	}
}
