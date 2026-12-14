package downloader

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fake is a Fetcher that counts calls and runs a behaviour per URL.
type fake struct {
	started  atomic.Int32
	inFlight atomic.Int32
	peak     atomic.Int32
	behave   func(ctx context.Context, n int32, url string) ([]byte, error)
}

func (f *fake) Fetch(ctx context.Context, url string) ([]byte, error) {
	n := f.started.Add(1)
	cur := f.inFlight.Add(1)
	defer f.inFlight.Add(-1)
	for {
		p := f.peak.Load()
		if cur <= p || f.peak.CompareAndSwap(p, cur) {
			break
		}
	}
	return f.behave(ctx, n, url)
}

func body(url string) []byte { return []byte("body of " + url) }

func urls(n int) []string {
	var us []string
	for i := range n {
		us = append(us, fmt.Sprintf("https://example.com/%d", i))
	}
	return us
}

type outcome struct {
	res [][]byte
	err error
}

// download runs DownloadAll, failing the test if it takes more than a second.
func download(t *testing.T, ctx context.Context, f Fetcher, us []string, limit int) ([][]byte, error) {
	t.Helper()
	done := make(chan outcome, 1)
	go func() {
		res, err := DownloadAll(ctx, f, us, limit)
		done <- outcome{res, err}
	}()
	select {
	case o := <-done:
		return o.res, o.err
	case <-time.After(time.Second):
		t.Fatal("DownloadAll did not return within a second")
		return nil, nil
	}
}

func checkBodies(t *testing.T, us []string, res [][]byte) {
	t.Helper()
	if len(res) != len(us) {
		t.Fatalf("got %d results for %d urls", len(res), len(us))
	}
	for i, u := range us {
		if string(res[i]) != string(body(u)) {
			t.Errorf("results[%d] = %q, want %q", i, res[i], body(u))
		}
	}
}

func TestInOrder(t *testing.T) {
	f := &fake{behave: func(_ context.Context, _ int32, url string) ([]byte, error) {
		return body(url), nil
	}}
	us := urls(30)
	res, err := download(t, context.Background(), f, us, 4)
	if err != nil {
		t.Fatalf("DownloadAll error = %v, want nil", err)
	}
	checkBodies(t, us, res)
	if p := f.peak.Load(); p > 4 {
		t.Errorf("%d fetches ran at the same time, want at most limit=4", p)
	}
	if n := f.inFlight.Load(); n != 0 {
		t.Errorf("%d fetches still running after DownloadAll returned", n)
	}
}

func TestEmptyAndTinyLimit(t *testing.T) {
	f := FetcherFunc(func(_ context.Context, url string) ([]byte, error) { return body(url), nil })
	res, err := download(t, context.Background(), f, nil, 3)
	if err != nil || len(res) != 0 {
		t.Errorf("DownloadAll(no urls) = %q, %v; want empty, nil", res, err)
	}
	us := urls(3)
	res, err = download(t, context.Background(), f, us, 0)
	if err != nil {
		t.Fatalf("DownloadAll(limit 0) error = %v, want nil (treat limit < 1 as 1)", err)
	}
	checkBodies(t, us, res)
}

// The first `limit` fetches each wait until `limit` fetches are running at
// once. A sequential downloader gets stuck here until the deadline.
func TestUsesFullLimit(t *testing.T) {
	const limit = 4
	allIn := make(chan struct{})
	f := &fake{behave: func(ctx context.Context, n int32, url string) ([]byte, error) {
		if n == limit {
			close(allIn)
		}
		if n <= limit {
			select {
			case <-allIn:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return body(url), nil
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	us := urls(12)
	res, err := download(t, ctx, f, us, limit)
	if err != nil {
		t.Fatalf("DownloadAll error = %v; are %d fetches really running at the same time?", err, limit)
	}
	checkBodies(t, us, res)
	if p := f.peak.Load(); p > limit {
		t.Errorf("%d fetches ran at the same time, want at most %d", p, limit)
	}
}

func TestFirstErrorCancelsTheRest(t *testing.T) {
	errBoom := errors.New("boom")
	const limit = 3
	us := urls(30)
	bad := us[2]
	f := &fake{behave: func(ctx context.Context, _ int32, url string) ([]byte, error) {
		if url == bad {
			return nil, errBoom
		}
		<-ctx.Done() // every other fetch hangs until it is cancelled
		return nil, ctx.Err()
	}}
	res, err := download(t, context.Background(), f, us, limit)
	if !errors.Is(err, errBoom) {
		t.Fatalf("DownloadAll error = %v, want the first error (boom), wrapped", err)
	}
	if !strings.Contains(err.Error(), bad) {
		t.Errorf("error %q should mention the failing url %s", err, bad)
	}
	if res != nil {
		t.Errorf("results = %q, want nil on error", res)
	}
	if n := f.inFlight.Load(); n != 0 {
		t.Errorf("%d fetches still running after DownloadAll returned", n)
	}
	if n := f.started.Load(); n > 2*limit {
		t.Errorf("%d fetches were started; after the first error no new fetches should start", n)
	}
}

func TestCallerCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fake{behave: func(ctx context.Context, n int32, _ string) ([]byte, error) {
		if n == 2 {
			cancel() // the caller gives up while downloads are running
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	res, err := download(t, ctx, f, urls(20), 2)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("DownloadAll error = %v, want one wrapping context.Canceled", err)
	}
	if res != nil {
		t.Errorf("results = %q, want nil on error", res)
	}
	if n := f.inFlight.Load(); n != 0 {
		t.Errorf("%d fetches still running after DownloadAll returned", n)
	}
}
