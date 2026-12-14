package pubsub

import "sync/atomic"

// Subscription is one subscriber's view of a topic.
type Subscription[T any] struct {
	broker  *Broker[T]
	topic   string
	ch      chan T
	dropped atomic.Int64
	stop    func() bool // unregisters the context.AfterFunc hook
}

// C returns the channel on which messages arrive. It is closed when the
// subscription ends, so `for msg := range sub.C()` terminates.
func (s *Subscription[T]) C() <-chan T { return s.ch }

// Topic returns the subscribed topic.
func (s *Subscription[T]) Topic() string { return s.topic }

// Dropped returns how many messages this subscriber missed because its
// buffer was full.
func (s *Subscription[T]) Dropped() int64 { return s.dropped.Load() }

// Cancel ends the subscription: it is removed from the broker and its
// channel is closed. Messages already buffered can still be received.
// Cancel is idempotent and safe to call concurrently with anything else.
func (s *Subscription[T]) Cancel() {
	s.broker.remove(s)
	if s.stop != nil {
		s.stop() // no need to watch the context any more
	}
}
