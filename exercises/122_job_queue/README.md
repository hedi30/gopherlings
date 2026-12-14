# 122 job_queue (final boss)

A background job queue service: a worker pool, retries with exponential backoff,
permanent errors, panic recovery, graceful and forced shutdown, structured logs,
and an HTTP API.

```go
q := jobqueue.New(sendEmail, jobqueue.Options{
	Workers: 8, QueueSize: 100, MaxAttempts: 5,
	BaseDelay: time.Second, MaxDelay: time.Minute,
	Logger: slog.Default(),
})
http.Handle("/", q.Handler())
...
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
q.Shutdown(ctx) // finish what's queued, but no longer than 30s
```

## Given

`clock.go` (Clock), `job.go` (types, options, errors, `Permanent`, `isPermanent`),
`New`, `worker`, `update`, `Handler` (routes), `writeJSON`.

## You implement

### `Backoff(attempt, base, maxDelay)` (backoff.go)

`base * 2^(attempt-1)`, capped at `maxDelay` (`<= 0` means no cap). Attempts below 1 count as 1,
and `base <= 0` gives 0. It **must not overflow**: stop doubling before it would.

### `Submit(payload)`

- Under `q.mu`: `ErrClosed` if closed. Otherwise do a **non-blocking** send of a new `*job`
  (state `queued`) on `q.jobs`, and return `ErrQueueFull` if the send would block.
- IDs are `job-1`, `job-2`, ... A rejected submission does not use up a number.
- Record accepted jobs in `q.byID`.

### `Job(id)` and `Stats()`

Return snapshots under the lock. `LastError` is `lastErr.Error()`, or `""` if there is no error.
In `Stats`, `Running` counts both `running` and `retrying`.

### `process(j)`: one job, start to finish

```
if q.ctx is already canceled:   -> canceled (0 attempts), log "job canceled"
for attempt = 1, 2, ...:
    state running, attempts = attempt, lastErr = nil
    err := q.run(payload)
    success                         -> succeeded, log Info "job succeeded" (id, attempts)
    q.ctx canceled                  -> canceled (keep err), log Warn "job canceled" (id)
    last attempt, or permanent err  -> failed (keep err), log Error "job failed" (id, attempts, error)
    otherwise:
        delay := Backoff(attempt, ...)
        state retrying (keep err), log Warn "job attempt failed" (id, attempt, retry_in, error)
        wait for q.clock.After(delay), or q.ctx.Done() -> canceled, log Warn "job canceled" (id)
```

Log attributes are exact. `error` is `err.Error()` and `retry_in` is `delay.String()`:

| msg                    | level | attrs                                   |
|------------------------|-------|-----------------------------------------|
| `job succeeded`        | INFO  | `id`, `attempts`                        |
| `job attempt failed`   | WARN  | `id`, `attempt`, `retry_in`, `error`    |
| `job failed`           | ERROR | `id`, `attempts`, `error`               |
| `job canceled`         | WARN  | `id`                                    |

### `run(payload)`

Calls the handler with `q.ctx`. A **panic** becomes the error `panic: <value>`
(`defer` + `recover` + a named result).

### `Shutdown(ctx)`

1. Under the lock, mark the queue closed and `close(q.jobs)`, but only once. Workers then drain what's left.
2. Wait for the workers (`q.wg.Wait()` in a goroutine that closes a `done` channel).
3. If `done` comes first, return nil. If `ctx.Done()` comes first, call `q.cancel()`
   (handlers and backoff waits see it, and queued jobs get canceled), **still wait** for
   `done`, and return `ctx.Err()`.
4. Calling it twice is fine. Call `q.cancel()` on the happy path too, to free the context.

### HTTP (`http.go`)

| request                       | response |
|-------------------------------|----------|
| `POST /jobs {"payload": "x"}` | 202 `{"id": "job-N"}`; 400 `{"error": "invalid JSON: ..."}` (strict: unknown fields rejected); 503 `{"error": <Submit's error>}` |
| `GET /jobs/{id}`              | 200 JobInfo; 404 `{"error": "job not found"}` |
| `GET /status`                 | 200 Stats |

## Testing notes

The tests use the same `fakeClock` as exercise 115 and run with `-race`. Some of them
check log records, so match the messages and attribute names exactly.
