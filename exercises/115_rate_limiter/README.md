# 115 rate_limiter

A **token-bucket rate limiter** with an injected clock, plus an HTTP middleware
that answers `429 Too Many Requests`.

```go
lim := ratelimit.New(10, 20, nil) // 10 req/s, bursts of 20, real clock
http.ListenAndServe(":8080", ratelimit.Middleware(lim, mux))

// or, in a worker:
if err := lim.Wait(ctx); err != nil { return err }
```

## The bucket

- Capacity `burst`, refilled continuously at `rate` tokens/second, **starts full**.
- Tokens are `float64`. Nothing runs in the background: every method first calls
  `refill`, which adds `elapsed * rate` (capped at `burst`) and remembers "now".
- If the clock goes **backwards**, add nothing, but still remember the new reading.

## API

| func / method       | behaviour                                                                    |
|---------------------|------------------------------------------------------------------------------|
| `New(rate, burst, clk)` | panics on `rate <= 0` or `burst < 1`; nil clock = `SystemClock` (given)  |
| `Tokens()`          | tokens available now                                                         |
| `Allow()`           | `AllowN(1)` (given)                                                          |
| `AllowN(n)`         | all or nothing; `n <= 0` -> true and takes nothing; `n > burst` -> false     |
| `Delay()`           | time until 1 token is available, 0 if available, **rounded up** to the ns    |
| `Wait(ctx)`         | take a token, sleeping on `clock.After` as needed; honours ctx (see below)   |
| `Middleware(l, h)`  | 1 token per request; else 429 + `Retry-After: <ceil(seconds), min 1>`        |

### Wait

1. If `ctx` is already done, return `ctx.Err()` without taking anything.
2. If a token is available, take it and return nil - without sleeping.
3. Otherwise sleep for `Delay()` using `select` on `ctx.Done()` and `clock.After(d)`.
4. After waking, **re-check**: another goroutine may have taken the token. Loop.

Never hold the mutex while sleeping.

## Testing notes

`clock_test.go` contains a `fakeClock`: time only moves on `Advance`, and
`BlockUntil(t, n)` waits until n goroutines are sleeping on `After`. That is how the
tests check `Wait` deterministically, without real sleeps. All tests run with `-race`.
