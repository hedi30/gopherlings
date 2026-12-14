package fetch

import (
	"context"
	"errors"
	"testing"
	"time"
)

type ctxKey struct{}

func TestFetchAll(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKey{}, "caller")
	fetch := func(ctx context.Context, url string) (string, error) {
		if ctx.Value(ctxKey{}) != "caller" {
			t.Errorf("fetch(%s) did not receive the caller's context", url)
		}
		return "<" + url + ">", nil
	}
	got, err := FetchAll(ctx, []string{"a", "b"}, fetch)
	if err != nil || len(got) != 2 || got[0] != "<a>" || got[1] != "<b>" {
		t.Errorf("FetchAll = %q, %v; want [<a> <b>], nil", got, err)
	}
}

func TestFetchAllStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	fetch := func(ctx context.Context, url string) (string, error) {
		calls++
		cancel() // the user hits Ctrl-C during the first download
		return url, nil
	}
	got, err := FetchAll(ctx, []string{"a", "b", "c"}, fetch)
	if calls != 1 {
		t.Errorf("fetch was called %d times after cancellation, want 1", calls)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("FetchAll after cancel: err = %v, want context.Canceled", err)
	}
	if len(got) != 1 {
		t.Errorf("FetchAll after cancel returned %q, want the 1 body fetched before", got)
	}
}

func TestSleep(t *testing.T) {
	if err := Sleep(context.Background(), 10*time.Millisecond); err != nil {
		t.Errorf("Sleep(10ms) = %v, want nil", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := Sleep(ctx, 3*time.Second)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Sleep(3s) with a 20ms deadline took %v", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Sleep with an expired deadline = %v, want context.DeadlineExceeded", err)
	}
}

func TestRetryGivesUpOnCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := Retry(ctx, 5, 2*time.Second, func(context.Context) error { return errors.New("flaky") })
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Retry kept going for %v after its context expired", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Retry = %v, want context.DeadlineExceeded", err)
	}
}
