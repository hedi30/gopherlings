# 120 pubsub

A generic, in-process publish/subscribe broker with per-subscriber buffers,
slow-subscriber protection and clean shutdown.

```go
b := pubsub.New[Event]()
sub, _ := b.Subscribe(ctx, "orders", 64)
go func() {
	for ev := range sub.C() { // ends when the subscription ends
		handle(ev)
	}
}()
b.Publish("orders", Event{...})
...
b.Close()
```

## Spec

| method                       | behaviour |
|------------------------------|-----------|
| `New[T]()`                   | empty broker (given) |
| `Subscribe(ctx, topic, buf)` | new subscription with a channel of capacity `max(1, buf)`; `ErrClosed` (and nil) after Close |
| `Publish(topic, msg)`        | **non-blocking** send to every subscriber of `topic`; returns how many got it; full buffer = dropped + `Dropped()`++; `ErrClosed` after Close |
| `Subscribers(topic)`         | number of active subscriptions on `topic` |
| `Close()`                    | closes every subscription's channel; idempotent |
| `Subscription.Cancel()`      | removes it and closes its channel; idempotent |
| `C()`, `Topic()`, `Dropped()`| given |

A subscription ends, and its channel is closed **exactly once**, when the first of these happens:
`Cancel()`, its `ctx` is done (also if it was already done when subscribing), or `Close()`.
Messages already in the buffer can still be read after that.

## The locking rule

`Publish` sends while holding `b.mu.RLock()`. Every `close(ch)` happens while holding
`b.mu.Lock()`. A send can then never meet a closed channel. Whether a subscription
is still in `b.topics` tells you whether its channel is still open. Use that to
close it only once (`remove` does this; `Close` empties the map).

Drop empty per-topic maps when the last subscriber leaves, so topics don't leak.

## Gotchas

- `context.AfterFunc(ctx, f)` runs `f` in its **own goroutine**, possibly right away
  if `ctx` is already done. It returns a `stop` func. If `f` reads the field you are
  still assigning `stop` to, that is a data race. Let the hook call `b.remove(s)`
  directly.
- Register the hook only **after** the subscription is in the map.
- `for s := range subs` over a map is fine inside Publish: order doesn't matter there.
- The tests run with `-race`, including a chaos test that does everything at once.
