// The final boss ʕ•̀ω•́ʔ✧ - a background job queue, the kind of thing every
// web service grows sooner or later (sending emails, resizing images,
// calling flaky third-party APIs). It pulls together almost everything in
// this course:
//
//   - a worker pool: N goroutines ranging over a buffered channel
//   - a sync.Mutex-guarded map of job records, read by Stats/Job/HTTP
//   - retries with exponential backoff (backoff.go), sleeping on an
//     injected Clock so the tests control time
//   - permanent errors detected with errors.As, panics turned into errors
//     with recover
//   - graceful shutdown: stop accepting, finish what's queued, and if the
//     caller's deadline runs out, cancel everything via context
//   - structured logging with log/slog
//   - a JSON HTTP API (http.go) for submitting and inspecting jobs
//
// The concurrency rule that keeps this race-free and panic-free: the jobs
// channel is only sent on (Submit) and closed (Shutdown) while holding q.mu,
// and q.closed records whether it has been closed.
//
// Read README.md - it is the spec, including the exact log messages. Then
// fill in the TODOs in backoff.go, queue.go and http.go.

package jobqueue

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Queue runs jobs on a pool of workers. Create one with New.
type Queue struct {
	handler     Handler
	maxAttempts int
	baseDelay   time.Duration
	maxDelay    time.Duration
	clock       Clock
	log         *slog.Logger

	ctx    context.Context // canceled on forced shutdown; handlers get it
	cancel context.CancelFunc
	wg     sync.WaitGroup // tracks the workers

	mu     sync.Mutex
	jobs   chan *job // waiting jobs
	closed bool      // jobs has been closed
	byID   map[string]*job
	nextID int
}

// job is the queue's record of one job. All fields except id and payload
// are guarded by Queue.mu.
type job struct {
	id       string
	payload  string
	state    State
	attempts int
	lastErr  error
}

// New creates a queue and starts its workers.
func New(h Handler, opts Options) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &Queue{
		handler:     h,
		maxAttempts: max(1, opts.MaxAttempts),
		baseDelay:   opts.BaseDelay,
		maxDelay:    opts.MaxDelay,
		clock:       opts.Clock,
		log:         opts.Logger,
		ctx:         ctx,
		cancel:      cancel,
		jobs:        make(chan *job, max(1, opts.QueueSize)),
		byID:        make(map[string]*job),
	}
	if q.clock == nil {
		q.clock = SystemClock
	}
	if q.log == nil {
		q.log = slog.New(slog.DiscardHandler)
	}
	for range max(1, opts.Workers) {
		q.wg.Go(q.worker)
	}
	return q
}

// Submit enqueues a job and returns its ID: "job-1", "job-2", ... in
// submission order. It never blocks: if QueueSize jobs are already waiting
// it returns ErrQueueFull, and after Shutdown it returns ErrClosed. A
// rejected job does not use up an ID.
func (q *Queue) Submit(payload string) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return "", ErrClosed
	}
	j := &job{id: fmt.Sprintf("job-%d", q.nextID+1), payload: payload, state: Queued}
	select {
	case q.jobs <- j:
	default:
		return "", ErrQueueFull
	}
	q.nextID++
	q.byID[j.id] = j
	return j.id, nil
}

// Job returns a snapshot of the job with the given ID.
func (q *Queue) Job(id string) (JobInfo, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j, ok := q.byID[id]
	if !ok {
		return JobInfo{}, false
	}
	info := JobInfo{ID: j.id, Payload: j.payload, State: j.state, Attempts: j.attempts}
	if j.lastErr != nil {
		info.LastError = j.lastErr.Error()
	}
	return info, true
}

// Stats counts the jobs by state.
func (q *Queue) Stats() Stats {
	q.mu.Lock()
	defer q.mu.Unlock()
	var s Stats
	for _, j := range q.byID {
		switch j.state {
		case Queued:
			s.Queued++
		case Running, Retrying:
			s.Running++
		case Succeeded:
			s.Succeeded++
		case Failed:
			s.Failed++
		case Canceled:
			s.Canceled++
		}
	}
	return s
}

// Shutdown stops accepting jobs and waits until every queued and running
// job is finished. If ctx is done first, it cancels the context the
// handlers run with (and any backoff waits), waits for the workers to exit
// - remaining jobs end up Canceled - and returns ctx.Err(). Otherwise it
// returns nil. Calling Shutdown more than once is fine.
func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		close(q.jobs)
	}
	q.mu.Unlock()

	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		q.cancel() // release the context's resources
		return nil
	case <-ctx.Done():
		q.cancel()
		<-done
		return ctx.Err()
	}
}

// worker processes jobs until the channel is closed and drained.
func (q *Queue) worker() {
	for j := range q.jobs {
		q.process(j)
	}
}

// update changes a job's record under the lock.
func (q *Queue) update(j *job, state State, attempts int, err error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j.state, j.attempts, j.lastErr = state, attempts, err
}

// process runs one job to completion: attempts, backoff, final state, logs.
// See README.md for the exact sequence and log messages.
func (q *Queue) process(j *job) {
	if q.ctx.Err() != nil { // forced shutdown: don't even start
		q.update(j, Canceled, 0, nil)
		q.log.Warn("job canceled", "id", j.id)
		return
	}
	for attempt := 1; ; attempt++ {
		q.update(j, Running, attempt, nil)
		err := q.run(j.payload)
		if err == nil {
			q.update(j, Succeeded, attempt, nil)
			q.log.Info("job succeeded", "id", j.id, "attempts", attempt)
			return
		}
		if q.ctx.Err() != nil {
			q.update(j, Canceled, attempt, err)
			q.log.Warn("job canceled", "id", j.id)
			return
		}
		if attempt >= q.maxAttempts || isPermanent(err) {
			q.update(j, Failed, attempt, err)
			q.log.Error("job failed", "id", j.id, "attempts", attempt, "error", err.Error())
			return
		}

		delay := Backoff(attempt, q.baseDelay, q.maxDelay)
		q.update(j, Retrying, attempt, err)
		q.log.Warn("job attempt failed", "id", j.id, "attempt", attempt, "retry_in", delay.String(), "error", err.Error())
		select {
		case <-q.ctx.Done():
			q.update(j, Canceled, attempt, err)
			q.log.Warn("job canceled", "id", j.id)
			return
		case <-q.clock.After(delay):
		}
	}
}

// run calls the handler, turning a panic into an error "panic: <value>" so
// that one bad job cannot crash the whole process.
func (q *Queue) run(payload string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return q.handler(q.ctx, payload)
}
