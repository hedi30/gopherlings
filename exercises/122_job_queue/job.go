package jobqueue

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// Handler does the actual work of a job. It must honour ctx: when the
// queue is shut down forcefully, ctx is canceled.
type Handler func(ctx context.Context, payload string) error

// State is the lifecycle state of a job.
//
//	queued -> running -> succeeded
//	             |  ^
//	             v  |
//	           retrying         (failed attempt, waiting for the backoff)
//	             |
//	             v
//	           failed           (out of attempts, or a permanent error)
//
// Any job that is queued, running or retrying when the queue is shut down
// forcefully ends up canceled.
type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Retrying  State = "retrying"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Canceled  State = "canceled"
)

// JobInfo is a snapshot of one job, as returned by Queue.Job and by
// GET /jobs/{id}.
type JobInfo struct {
	ID        string `json:"id"`
	Payload   string `json:"payload"`
	State     State  `json:"state"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error,omitempty"`
}

// Stats counts jobs by state, as returned by Queue.Stats and GET /status.
// Running includes jobs waiting to retry.
type Stats struct {
	Queued    int `json:"queued"`
	Running   int `json:"running"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Canceled  int `json:"canceled"`
}

// Options configures a Queue. Zero values get sensible defaults.
type Options struct {
	Workers     int           // concurrent workers; < 1 means 1
	QueueSize   int           // jobs that may wait for a worker; < 1 means 1
	MaxAttempts int           // attempts per job, including the first; < 1 means 1
	BaseDelay   time.Duration // backoff after the first failed attempt
	MaxDelay    time.Duration // backoff cap; <= 0 means no cap
	Clock       Clock         // nil means SystemClock
	Logger      *slog.Logger  // nil means discard all logs
}

var (
	// ErrClosed is returned by Submit after Shutdown has been called.
	ErrClosed = errors.New("jobqueue: queue is shut down")
	// ErrQueueFull is returned by Submit when QueueSize jobs are already waiting.
	ErrQueueFull = errors.New("jobqueue: queue is full")
)

// permanentError marks an error that must not be retried.
type permanentError struct{ err error }

func (e *permanentError) Error() string { return e.err.Error() }
func (e *permanentError) Unwrap() error { return e.err }

// Permanent wraps err so that the queue does not retry the job. Handlers
// use it for errors that will never go away, like invalid input:
//
//	return jobqueue.Permanent(fmt.Errorf("bad payload %q", payload))
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanentError{err}
}

// isPermanent reports whether err (or anything it wraps) is permanent.
func isPermanent(err error) bool {
	var pe *permanentError
	return errors.As(err, &pe)
}
