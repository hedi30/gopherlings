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
	s := &Subscription[T]{
		broker: b,
		topic:  topic,
		ch:     make(chan T, max(1, buffer)),
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrClosed
	}
	subs := b.topics[topic]
	if subs == nil {
		subs = make(map[*Subscription[T]]struct{})
		b.topics[topic] = subs
	}
	subs[s] = struct{}{}
	b.mu.Unlock()

	// Register the context hook only after the subscription is in the map,
	// so an already-done ctx cancels a subscription that really exists.
	// The hook may run right away on another goroutine - while we are still
	// assigning s.stop - so it must not touch s.stop (that would be a race).
	s.stop = context.AfterFunc(ctx, func() { b.remove(s) })
	return s, nil
}

// Publish sends msg to every current subscriber of topic without blocking.
// Subscribers whose buffer is full miss the message, and their Dropped
// counter goes up. Publish returns how many subscribers received it, or
// ErrClosed if the broker is closed.
func (b *Broker[T]) Publish(topic string, msg T) (int, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return 0, ErrClosed
	}
	delivered := 0
	for s := range b.topics[topic] {
		select {
		case s.ch <- msg:
			delivered++
		default:
			s.dropped.Add(1)
		}
	}
	return delivered, nil
}

// Subscribers returns the number of active subscribers of topic.
func (b *Broker[T]) Subscribers(topic string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.topics[topic])
}

// Close ends every subscription (closing their channels) and makes future
// Publish and Subscribe calls fail with ErrClosed. Calling Close more than
// once is fine.
func (b *Broker[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for topic, subs := range b.topics {
		for s := range subs {
			close(s.ch)
		}
		delete(b.topics, topic)
	}
}

// remove takes s out of the broker and closes its channel, unless that
// already happened. It reports whether it did anything.
func (b *Broker[T]) remove(s *Subscription[T]) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	subs := b.topics[s.topic]
	if _, ok := subs[s]; !ok {
		return false // already canceled, or removed by Close
	}
	delete(subs, s)
	if len(subs) == 0 {
		delete(b.topics, s.topic)
	}
	close(s.ch)
	return true
}
