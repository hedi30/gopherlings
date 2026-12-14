package jobqueue

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// logBuffer collects JSON log lines safely from many goroutines.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// records returns every log record as a map.
func (b *logBuffer) records(t *testing.T) []map[string]any {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []map[string]any
	for line := range strings.Lines(b.buf.String()) {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("bad log line %q: %v", line, err)
		}
		out = append(out, m)
	}
	return out
}

func newLogger() (*slog.Logger, *logBuffer) {
	lb := &logBuffer{}
	return slog.New(slog.NewJSONHandler(lb, &slog.HandlerOptions{Level: slog.LevelDebug})), lb
}

// waitFor polls cond until it is true, failing the test after 2s.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func waitState(t *testing.T, q *Queue, id string, want State) JobInfo {
	t.Helper()
	var info JobInfo
	waitFor(t, fmt.Sprintf("%s to be %s", id, want), func() bool {
		info, _ = q.Job(id)
		return info.State == want
	})
	return info
}

func mustSubmit(t *testing.T, q *Queue, payload string) string {
	t.Helper()
	id, err := q.Submit(payload)
	if err != nil {
		t.Fatalf("Submit(%q) error: %v", payload, err)
	}
	return id
}

func shutdown(t *testing.T, q *Queue) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := q.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown error: %v", err)
	}
}

func TestBackoff(t *testing.T) {
	s := time.Second
	tests := []struct {
		attempt   int
		base, max time.Duration
		want      time.Duration
	}{
		{1, s, 10 * s, s},
		{2, s, 10 * s, 2 * s},
		{3, s, 10 * s, 4 * s},
		{4, s, 10 * s, 8 * s},
		{5, s, 10 * s, 10 * s},
		{6, s, 10 * s, 10 * s},
		{0, s, 10 * s, s},
		{-3, s, 10 * s, s},
		{3, 100 * time.Millisecond, 0, 400 * time.Millisecond},
		{2, 3 * s, 2 * s, 2 * s},
		{4, 0, 10 * s, 0},
		{1000, s, time.Hour, time.Hour},
	}
	for _, tt := range tests {
		if got := Backoff(tt.attempt, tt.base, tt.max); got != tt.want {
			t.Errorf("Backoff(%d, %v, %v) = %v, want %v", tt.attempt, tt.base, tt.max, got, tt.want)
		}
	}
	// No cap and a huge attempt number: must not overflow into a negative
	// or tiny duration.
	if got := Backoff(1000, s, 0); got < 1000*time.Hour {
		t.Errorf("Backoff(1000, 1s, no cap) = %v: it overflowed", got)
	}
}

func TestRunsJobs(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	q := New(func(ctx context.Context, payload string) error {
		mu.Lock()
		seen = append(seen, payload)
		mu.Unlock()
		return nil
	}, Options{Workers: 3, QueueSize: 20})

	var ids []string
	for i := range 10 {
		ids = append(ids, mustSubmit(t, q, fmt.Sprint("p", i)))
	}
	if want := "job-1"; ids[0] != want || ids[9] != "job-10" {
		t.Errorf("IDs = %v, want job-1 ... job-10", ids)
	}
	shutdown(t, q)

	mu.Lock()
	slices.Sort(seen)
	mu.Unlock()
	if want := []string{"p0", "p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9"}; !slices.Equal(seen, want) {
		t.Errorf("handler saw payloads %v, want %v (each exactly once)", seen, want)
	}
	for i, id := range ids {
		info, ok := q.Job(id)
		want := JobInfo{ID: id, Payload: fmt.Sprint("p", i), State: Succeeded, Attempts: 1}
		if !ok || info != want {
			t.Errorf("Job(%q) = %+v, %v; want %+v", id, info, ok, want)
		}
	}
	if got, want := q.Stats(), (Stats{Succeeded: 10}); got != want {
		t.Errorf("Stats() = %+v, want %+v", got, want)
	}
	if _, ok := q.Job("job-99"); ok {
		t.Errorf("Job(\"job-99\") reported an unknown job as found")
	}
}

func TestWorkersRunConcurrently(t *testing.T) {
	// Both jobs only finish if they are running at the same time.
	var wg sync.WaitGroup
	wg.Add(2)
	q := New(func(ctx context.Context, payload string) error {
		wg.Done()
		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
			return nil
		case <-time.After(2 * time.Second):
			return Permanent(errors.New("the other job never started: are there 2 workers?"))
		}
	}, Options{Workers: 2, QueueSize: 2})
	a := mustSubmit(t, q, "a")
	b := mustSubmit(t, q, "b")
	shutdown(t, q)
	for _, id := range []string{a, b} {
		if info, _ := q.Job(id); info.State != Succeeded {
			t.Errorf("%s: %+v", id, info)
		}
	}
}

func TestRetriesWithBackoff(t *testing.T) {
	clk := newFakeClock()
	logger, logs := newLogger()
	var mu sync.Mutex
	calls := 0
	q := New(func(ctx context.Context, payload string) error {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if calls < 3 {
			return fmt.Errorf("flaky #%d", calls)
		}
		return nil
	}, Options{Workers: 1, MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: 10 * time.Second, Clock: clk, Logger: logger})

	id := mustSubmit(t, q, "x")

	clk.BlockUntil(t, 1)
	if p := clk.Pending(); !slices.Equal(p, []time.Duration{time.Second}) {
		t.Fatalf("after the 1st failure the worker sleeps %v, want [1s]", p)
	}
	info, _ := q.Job(id)
	if want := (JobInfo{ID: id, Payload: "x", State: Retrying, Attempts: 1, LastError: "flaky #1"}); info != want {
		t.Fatalf("while backing off: Job = %+v, want %+v", info, want)
	}
	if s := q.Stats(); s.Running != 1 {
		t.Errorf("Stats().Running = %d while retrying, want 1 (retrying counts as running)", s.Running)
	}

	clk.Advance(time.Second)
	clk.BlockUntil(t, 1)
	if p := clk.Pending(); !slices.Equal(p, []time.Duration{2 * time.Second}) {
		t.Fatalf("after the 2nd failure the worker sleeps %v, want [2s]", p)
	}
	clk.Advance(2 * time.Second)

	info = waitState(t, q, id, Succeeded)
	if info.Attempts != 3 || info.LastError != "" {
		t.Errorf("final Job = %+v, want 3 attempts and no last_error", info)
	}
	shutdown(t, q)

	var warns []map[string]any
	var success map[string]any
	for _, r := range logs.records(t) {
		switch r["msg"] {
		case "job attempt failed":
			warns = append(warns, r)
		case "job succeeded":
			success = r
		}
	}
	if len(warns) != 2 {
		t.Fatalf(`got %d "job attempt failed" log records, want 2`, len(warns))
	}
	w := warns[1]
	if w["level"] != "WARN" || w["id"] != id || w["attempt"] != 2.0 || w["retry_in"] != "2s" || w["error"] != "flaky #2" {
		t.Errorf(`second "job attempt failed" record = %v, want level=WARN id=%s attempt=2 retry_in=2s error="flaky #2"`, w, id)
	}
	if success == nil || success["level"] != "INFO" || success["id"] != id || success["attempts"] != 3.0 {
		t.Errorf(`"job succeeded" record = %v, want level=INFO id=%s attempts=3`, success, id)
	}
}

func TestGivesUp(t *testing.T) {
	clk := newFakeClock()
	logger, logs := newLogger()
	q := New(func(ctx context.Context, payload string) error {
		return errors.New("always broken")
	}, Options{MaxAttempts: 2, BaseDelay: time.Minute, Clock: clk, Logger: logger})

	id := mustSubmit(t, q, "doomed")
	clk.BlockUntil(t, 1)
	clk.Advance(time.Minute)
	info := waitState(t, q, id, Failed)
	if info.Attempts != 2 || info.LastError != "always broken" {
		t.Errorf("Job = %+v, want 2 attempts and last_error \"always broken\"", info)
	}
	shutdown(t, q)
	if p := clk.Pending(); len(p) != 0 {
		t.Errorf("worker slept again after the last attempt: %v", p)
	}
	found := false
	for _, r := range logs.records(t) {
		if r["msg"] == "job failed" {
			found = true
			if r["level"] != "ERROR" || r["id"] != id || r["attempts"] != 2.0 || r["error"] != "always broken" {
				t.Errorf(`"job failed" record = %v`, r)
			}
		}
	}
	if !found {
		t.Errorf(`no "job failed" log record`)
	}
}

func TestPermanentErrorsAreNotRetried(t *testing.T) {
	clk := newFakeClock()
	q := New(func(ctx context.Context, payload string) error {
		return fmt.Errorf("validating: %w", Permanent(errors.New("bad input")))
	}, Options{MaxAttempts: 5, BaseDelay: time.Second, Clock: clk})
	id := mustSubmit(t, q, "?")
	info := waitState(t, q, id, Failed)
	if info.Attempts != 1 || info.LastError != "validating: bad input" {
		t.Errorf("Job = %+v, want 1 attempt and last_error \"validating: bad input\" (use errors.As: the permanent error may be wrapped)", info)
	}
	if p := clk.Pending(); len(p) != 0 {
		t.Errorf("worker is backing off %v after a permanent error", p)
	}
	shutdown(t, q)
	if Permanent(nil) != nil {
		t.Errorf("Permanent(nil) != nil")
	}
}

func TestPanicsAreRecovered(t *testing.T) {
	q := New(func(ctx context.Context, payload string) error {
		if payload == "bomb" {
			panic("boom")
		}
		return nil
	}, Options{Workers: 1, QueueSize: 2})
	bomb := mustSubmit(t, q, "bomb")
	ok := mustSubmit(t, q, "fine")
	shutdown(t, q)
	if info, _ := q.Job(bomb); info.State != Failed || info.LastError != "panic: boom" {
		t.Errorf("panicking job = %+v, want state failed and last_error \"panic: boom\"", info)
	}
	if info, _ := q.Job(ok); info.State != Succeeded {
		t.Errorf("job after the panic = %+v: the worker must survive a panicking handler", info)
	}
}

func TestQueueFull(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	q := New(func(ctx context.Context, payload string) error {
		if payload == "first" {
			close(started)
			<-release
		}
		return nil
	}, Options{Workers: 1, QueueSize: 1})

	first := mustSubmit(t, q, "first")
	<-started // the only worker is now busy
	second := mustSubmit(t, q, "second")
	if s := q.Stats(); s != (Stats{Queued: 1, Running: 1}) {
		t.Errorf("Stats() = %+v, want 1 queued and 1 running", s)
	}
	if id, err := q.Submit("third"); !errors.Is(err, ErrQueueFull) {
		t.Errorf("Submit on a full queue = (%q, %v), want ErrQueueFull", id, err)
	}
	close(release)
	shutdown(t, q)
	for _, id := range []string{first, second} {
		if info, _ := q.Job(id); info.State != Succeeded {
			t.Errorf("%s = %+v, want succeeded", id, info)
		}
	}
	if _, ok := q.Job("job-3"); ok {
		t.Errorf("the rejected job was recorded as job-3")
	}
}

func TestShutdownDrainsQueue(t *testing.T) {
	release := make(chan struct{})
	q := New(func(ctx context.Context, payload string) error {
		<-release
		return nil
	}, Options{Workers: 1, QueueSize: 3})
	waitState(t, q, mustSubmit(t, q, "0"), Running)
	for i := 1; i <= 3; i++ {
		mustSubmit(t, q, fmt.Sprint(i))
	}
	// The queue is now full, so a late Submit fails with ErrQueueFull until
	// Shutdown is called, and with ErrClosed afterwards.

	errc := make(chan error, 1)
	go func() { errc <- q.Shutdown(context.Background()) }()

	waitFor(t, "Submit to be rejected after Shutdown", func() bool {
		_, err := q.Submit("late")
		return errors.Is(err, ErrClosed)
	})
	select {
	case err := <-errc:
		t.Fatalf("Shutdown returned %v while jobs were still queued", err)
	default:
	}
	close(release)
	select {
	case err := <-errc:
		if err != nil {
			t.Fatalf("Shutdown = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Shutdown did not return after the jobs finished")
	}
	if got, want := q.Stats(), (Stats{Succeeded: 4}); got != want {
		t.Errorf("Stats() after graceful shutdown = %+v, want %+v (queued jobs still run)", got, want)
	}
	if err := q.Shutdown(context.Background()); err != nil {
		t.Errorf("second Shutdown = %v, want nil", err)
	}
}

func TestShutdownDeadline(t *testing.T) {
	logger, logs := newLogger()
	started := make(chan struct{})
	ran := make(chan string, 10)
	q := New(func(ctx context.Context, payload string) error {
		ran <- payload
		if payload == "stuck" {
			close(started)
			<-ctx.Done() // a well-behaved handler gives up on cancel
			return ctx.Err()
		}
		return nil
	}, Options{Workers: 1, QueueSize: 5, Logger: logger})
	stuck := mustSubmit(t, q, "stuck")
	waiting := mustSubmit(t, q, "waiting")
	<-started

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the deadline has already passed
	errc := make(chan error, 1)
	go func() { errc <- q.Shutdown(ctx) }()
	select {
	case err := <-errc:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Shutdown = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Shutdown with an expired context did not return: cancel the handlers' context")
	}

	if info, _ := q.Job(stuck); info.State != Canceled || info.Attempts != 1 {
		t.Errorf("running job after forced shutdown = %+v, want canceled after 1 attempt", info)
	}
	if info, _ := q.Job(waiting); info.State != Canceled || info.Attempts != 0 {
		t.Errorf("queued job after forced shutdown = %+v, want canceled with 0 attempts", info)
	}
	close(ran)
	for p := range ran {
		if p == "waiting" {
			t.Errorf("a queued job was started after the shutdown deadline passed")
		}
	}
	if got, want := q.Stats(), (Stats{Canceled: 2}); got != want {
		t.Errorf("Stats() = %+v, want %+v", got, want)
	}
	n := 0
	for _, r := range logs.records(t) {
		if r["msg"] == "job canceled" {
			n++
		}
	}
	if n != 2 {
		t.Errorf(`got %d "job canceled" log records, want 2`, n)
	}
}

func TestShutdownInterruptsBackoff(t *testing.T) {
	clk := newFakeClock()
	q := New(func(ctx context.Context, payload string) error {
		return errors.New("nope")
	}, Options{MaxAttempts: 3, BaseDelay: time.Hour, Clock: clk})
	id := mustSubmit(t, q, "x")
	clk.BlockUntil(t, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := q.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v, want context.DeadlineExceeded", err)
	}
	if info, _ := q.Job(id); info.State != Canceled || info.Attempts != 1 || info.LastError != "nope" {
		t.Errorf("job canceled during backoff = %+v, want canceled, 1 attempt, last_error \"nope\"", info)
	}
}

func TestConcurrentSubmit(t *testing.T) {
	q := New(func(ctx context.Context, payload string) error { return nil },
		Options{Workers: 4, QueueSize: 1000})
	var mu sync.Mutex
	ids := map[string]bool{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				id, err := q.Submit("x")
				if err != nil {
					t.Errorf("Submit: %v", err)
					return
				}
				mu.Lock()
				ids[id] = true
				mu.Unlock()
				q.Stats()
				q.Job(id)
			}
		})
	}
	wg.Wait()
	shutdown(t, q)
	if len(ids) != 400 {
		t.Errorf("400 submissions produced %d distinct IDs", len(ids))
	}
	if s := q.Stats(); s.Succeeded != 400 {
		t.Errorf("Stats() = %+v, want 400 succeeded", s)
	}
}

func TestDefaults(t *testing.T) {
	// Zero Options: 1 worker, queue of 1, 1 attempt, real clock, no logger.
	q := New(func(ctx context.Context, payload string) error {
		return errors.New("fail once and give up")
	}, Options{})
	id := mustSubmit(t, q, "x")
	info := waitState(t, q, id, Failed)
	if info.Attempts != 1 {
		t.Errorf("MaxAttempts 0 should mean 1 attempt, got %d", info.Attempts)
	}
	shutdown(t, q)
}
