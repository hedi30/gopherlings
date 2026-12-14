package pubsub

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"
)

// drain reads everything currently buffered in ch without blocking.
func drain[T any](ch <-chan T) []T {
	var out []T
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, v)
		default:
			return out
		}
	}
}

// waitClosed fails the test if ch is not closed within a second. Buffered
// messages are discarded.
func waitClosed[T any](t *testing.T, ch <-chan T, why string) {
	t.Helper()
	timeout := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatalf("channel was not closed: %s", why)
		}
	}
}

func mustSub[T any](t *testing.T, b *Broker[T], topic string, buf int) *Subscription[T] {
	t.Helper()
	s, err := b.Subscribe(context.Background(), topic, buf)
	if err != nil {
		t.Fatalf("Subscribe(%q) error: %v", topic, err)
	}
	if s == nil {
		t.Fatalf("Subscribe(%q) returned a nil subscription", topic)
	}
	return s
}

func TestFanOut(t *testing.T) {
	b := New[string]()
	s1 := mustSub(t, b, "news", 10)
	s2 := mustSub(t, b, "news", 10)
	other := mustSub(t, b, "sports", 10)
	if got := b.Subscribers("news"); got != 2 {
		t.Fatalf(`Subscribers("news") = %d, want 2`, got)
	}

	for _, m := range []string{"one", "two", "three"} {
		n, err := b.Publish("news", m)
		if err != nil || n != 2 {
			t.Fatalf("Publish(news, %q) = (%d, %v), want (2, nil)", m, n, err)
		}
	}
	want := []string{"one", "two", "three"}
	for i, s := range []*Subscription[string]{s1, s2} {
		if got := drain(s.C()); !slices.Equal(got, want) {
			t.Errorf("subscriber %d got %q, want %q (in order)", i+1, got, want)
		}
	}
	if got := drain(other.C()); len(got) != 0 {
		t.Errorf("sports subscriber got news messages: %q", got)
	}
	if s1.Topic() != "news" {
		t.Errorf("Topic() = %q, want news", s1.Topic())
	}
}

func TestPublishWithoutSubscribers(t *testing.T) {
	b := New[int]()
	n, err := b.Publish("void", 42)
	if n != 0 || err != nil {
		t.Errorf("Publish to empty topic = (%d, %v), want (0, nil)", n, err)
	}
}

func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	b := New[int]()
	slow := mustSub(t, b, "t", 2)
	fast := mustSub(t, b, "t", 100)

	done := make(chan []int)
	go func() {
		var delivered []int
		for i := range 5 {
			n, _ := b.Publish("t", i)
			delivered = append(delivered, n)
		}
		done <- delivered
	}()
	var delivered []int
	select {
	case delivered = <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a full subscriber - use a non-blocking send")
	}
	if want := []int{2, 2, 1, 1, 1}; !slices.Equal(delivered, want) {
		t.Errorf("Publish delivery counts = %v, want %v", delivered, want)
	}
	if got := drain(slow.C()); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("slow subscriber got %v, want [0 1] (the oldest messages; later ones are dropped)", got)
	}
	if got := slow.Dropped(); got != 3 {
		t.Errorf("slow.Dropped() = %d, want 3", got)
	}
	if got := drain(fast.C()); !slices.Equal(got, []int{0, 1, 2, 3, 4}) {
		t.Errorf("fast subscriber got %v, want all five", got)
	}
	if got := fast.Dropped(); got != 0 {
		t.Errorf("fast.Dropped() = %d, want 0", got)
	}
}

func TestBufferAtLeastOne(t *testing.T) {
	b := New[string]()
	for _, buf := range []int{0, -3} {
		s := mustSub(t, b, fmt.Sprint("t", buf), buf)
		if n, _ := b.Publish(fmt.Sprint("t", buf), "hi"); n != 1 {
			t.Errorf("Subscribe with buffer %d: Publish delivered to %d subscribers, want 1 (buffer < 1 means 1)", buf, n)
		}
		if got := drain(s.C()); len(got) != 1 {
			t.Errorf("buffer %d: received %q, want one message", buf, got)
		}
	}
}

func TestCancel(t *testing.T) {
	b := New[string]()
	s := mustSub(t, b, "t", 4)
	keep := mustSub(t, b, "t", 4)
	b.Publish("t", "before")
	s.Cancel()
	s.Cancel() // idempotent: must not panic (closing a closed channel would)

	if got := b.Subscribers("t"); got != 1 {
		t.Errorf("Subscribers after Cancel = %d, want 1", got)
	}
	if n, err := b.Publish("t", "after"); n != 1 || err != nil {
		t.Errorf("Publish after one Cancel = (%d, %v), want (1, nil)", n, err)
	}
	// Buffered messages survive Cancel; then the channel is closed.
	v, ok := <-s.C()
	if !ok || v != "before" {
		t.Errorf("first receive after Cancel = (%q, %v), want (\"before\", true)", v, ok)
	}
	if _, ok := <-s.C(); ok {
		t.Errorf("channel still open after Cancel (or got a message published after Cancel)")
	}
	if got := drain(keep.C()); !slices.Equal(got, []string{"before", "after"}) {
		t.Errorf("other subscriber got %q", got)
	}
	keep.Cancel()
	if got := b.Subscribers("t"); got != 0 {
		t.Errorf("Subscribers after both canceled = %d, want 0", got)
	}
}

func TestContextEndsSubscription(t *testing.T) {
	b := New[int]()
	ctx, cancel := context.WithCancel(context.Background())
	s, err := b.Subscribe(ctx, "t", 1)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	waitClosed(t, s.C(), "canceling the subscriber's context must end the subscription")
	if got := b.Subscribers("t"); got != 0 {
		t.Errorf("Subscribers after ctx cancel = %d, want 0", got)
	}
	s.Cancel() // still safe

	// An already-done context: the subscription ends right away.
	s2, err := b.Subscribe(ctx, "t", 1)
	if err != nil {
		t.Fatal(err)
	}
	waitClosed(t, s2.C(), "subscribing with a done context")
}

func TestClose(t *testing.T) {
	b := New[string]()
	a := mustSub(t, b, "a", 2)
	c := mustSub(t, b, "c", 2)
	b.Publish("a", "last words")
	b.Close()
	b.Close() // idempotent

	if v, ok := <-a.C(); !ok || v != "last words" {
		t.Errorf("buffered message lost on Close: got (%q, %v)", v, ok)
	}
	waitClosed(t, a.C(), "Close must close every subscription")
	waitClosed(t, c.C(), "Close must close every subscription")

	if _, err := b.Publish("a", "x"); !errors.Is(err, ErrClosed) {
		t.Errorf("Publish after Close error = %v, want ErrClosed", err)
	}
	if s, err := b.Subscribe(context.Background(), "a", 1); !errors.Is(err, ErrClosed) || s != nil {
		t.Errorf("Subscribe after Close = (%v, %v), want (nil, ErrClosed)", s, err)
	}
	a.Cancel() // must not double-close
	if got := b.Subscribers("a"); got != 0 {
		t.Errorf("Subscribers after Close = %d, want 0", got)
	}
}

func TestStructMessages(t *testing.T) {
	type event struct {
		ID   int
		Kind string
	}
	b := New[event]()
	s := mustSub(t, b, "orders", 1)
	b.Publish("orders", event{7, "created"})
	if got := <-s.C(); got != (event{7, "created"}) {
		t.Errorf("got %+v", got)
	}
}

func TestConcurrentChaos(t *testing.T) {
	// Publishers, subscribers coming and going, contexts ending, and a final
	// Close - all at once. Must not panic, deadlock or race.
	b := New[int]()
	var wg sync.WaitGroup
	for p := range 4 {
		wg.Go(func() {
			for i := range 300 {
				if _, err := b.Publish(fmt.Sprint("t", i%3), p*1000+i); err != nil && !errors.Is(err, ErrClosed) {
					t.Errorf("Publish: %v", err)
				}
			}
		})
	}
	for range 4 {
		wg.Go(func() {
			for i := range 100 {
				ctx, cancel := context.WithCancel(context.Background())
				s, err := b.Subscribe(ctx, fmt.Sprint("t", i%3), 2)
				if err != nil {
					cancel()
					continue
				}
				drain(s.C())
				if i%2 == 0 {
					s.Cancel()
				}
				cancel()
				s.Cancel()
			}
		})
	}
	wg.Go(func() {
		time.Sleep(5 * time.Millisecond)
		b.Close()
	})
	wg.Wait()
}
