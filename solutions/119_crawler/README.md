# 119 crawler

A concurrent, bounded, cancellable web crawler over a pluggable `Fetcher`.

```go
results, err := crawler.Crawl(ctx, httpFetcher, "https://go.dev",
	crawler.Options{MaxDepth: 2, Concurrency: 8})
for _, r := range results {
	fmt.Println(r.Depth, r.URL, r.Err)
}
```

## Spec

- `Fetcher` (in `fetcher.go`, done) returns the links on a page.
- Start at `start` (depth 0). Follow links up to `MaxDepth` (negative = 0).
- **Each URL is fetched at most once** per crawl, even with cycles and self-links.
- `Depth` is the **shortest** link distance from the start.
- At most `Concurrency` fetches in flight at any moment (below 1 = 1).
  But fetches must really run **concurrently** up to that limit.
- A failing fetch becomes a `Result` with `Err` set. Its links (none) are not followed,
  and the crawl goes on. Fetch errors never become `Crawl`'s error.
- Results: one per started fetch, **sorted by URL**.
- Cancellation: once `ctx` is done, start no new fetches, **wait for running ones**,
  then return the results so far and `ctx.Err()`. With an already-canceled
  context, nothing is fetched.

## Suggested design: level-by-level BFS

```
level 0: [start]
   fetch all of the level concurrently (semaphore + WaitGroup), wait
   collect links -> drop the ones in `seen` -> mark them seen -> level 1
repeat until the level is empty, MaxDepth is reached, or ctx is done
```

`fetchLevel` does one level. Give each goroutine its own slice index to write
to, and you need no mutex for the results. `seen` is only touched by `Crawl`'s
goroutine, between levels.

## Gotchas

- `select { case sem <- struct{}{}: case <-ctx.Done(): }`: when **both** are ready,
  `select` picks one at random. Check `ctx.Err()` again after acquiring.
- `wg.Go(func() { ... })` (Go 1.25+) does Add/Done for you. Since Go 1.22, each loop
  iteration has its own `i` and `u`, so capturing them is safe.
- Release the semaphore with `defer`, so an early return can't leak a slot.
- Tests run with `-race` and check the in-flight count after `Crawl` returns.
