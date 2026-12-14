// A publish/subscribe broker: publishers send messages to a topic, and every
// subscriber of that topic gets a copy on its own channel. Event buses, chat
// rooms and websocket fan-out all look like this.
//
// The interesting part is what happens when a subscriber is SLOW. If Publish
// did a plain `ch <- msg`, one stuck reader would block every publisher -
// the whole system grinds to a halt because of its slowest member. Instead
// each subscriber gets a buffered channel and Publish does a non-blocking send:
//
//	select {
//	case ch <- msg: // delivered
//	default:        // buffer full: drop it for this subscriber, count the drop
//	}
//
// The other classic trap is closing. Sending on a closed channel PANICS, so
// a channel may only be closed when no Publish can be sending on it. Here
// the rule is: Publish sends while holding b.mu.RLock(); anything that
// closes a channel holds b.mu.Lock(). The lock makes "send" and "close"
// mutually exclusive.
//
// Subscriptions end in three ways: Cancel(), the subscriber's context being
// done (see context.AfterFunc), or Broker.Close(). Each must close the
// channel exactly once - closing twice panics too.
//
// Read README.md, then implement the TODOs in broker.go and subscription.go.

package pubsub

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed is returned by Publish and Subscribe after Close.
var ErrClosed = errors.New("pubsub: broker closed")

// Broker fans messages of type T out to subscribers by topic.
// It is safe for concurrent use. Create one with New.
type Broker[T any] struct {
	mu     sync.RWMutex
	topics map[string]map[*Subscription[T]]struct{}
	closed bool
}

// New returns a ready-to-use broker.
func New[T any]() *Broker[T] {
	return &Broker[T]{topics: make(map[string]map[*Subscription[T]]struct{})}
}

// Subscribe registers a new subscriber for topic with a channel buffer of
// the given size (values below 1 mean 1). The subscription ends - and its
// channel is closed - when Cancel is called, when ctx is done, or when the
// broker is closed. Subscribe returns ErrClosed if the broker is closed.
func (b *Broker[T]) Subscribe(ctx context.Context, topic string, buffer int) (*Subscription[T], error) {
	// TODO: build the subscription, add it under the write lock (unless closed),
	// then hook up ctx with context.AfterFunc (see README.md).
	panic("TODO")
}

// Publish sends msg to every current subscriber of topic without blocking.
// Subscribers whose buffer is full miss the message, and their Dropped
// counter goes up. Publish returns how many subscribers received it, or
// ErrClosed if the broker is closed.
func (b *Broker[T]) Publish(topic string, msg T) (int, error) {
	// TODO: RLock, then a select with a default case per subscriber.
	panic("TODO")
}

// Subscribers returns the number of active subscribers of topic.
func (b *Broker[T]) Subscribers(topic string) int {
	// TODO
	panic("TODO")
}

// Close ends every subscription (closing their channels) and makes future
// Publish and Subscribe calls fail with ErrClosed. Calling Close more than
// once is fine.
func (b *Broker[T]) Close() {
	// TODO
	panic("TODO")
}

// remove takes s out of the broker and closes its channel, unless that
// already happened. It reports whether it did anything.
func (b *Broker[T]) remove(s *Subscription[T]) bool {
	// TODO
	panic("TODO")
}
