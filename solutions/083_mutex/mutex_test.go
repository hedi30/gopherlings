package mutex

import (
	"sync"
	"testing"
)

func TestTallySequential(t *testing.T) {
	tl := NewTally()
	tl.Vote("tabs")
	tl.Vote("spaces")
	tl.Vote("tabs")
	if got := tl.Count("tabs"); got != 2 {
		t.Errorf("Count(tabs) = %d, want 2", got)
	}
	if got := tl.Count("emacs"); got != 0 {
		t.Errorf("Count(emacs) = %d, want 0", got)
	}
}

func TestTallyConcurrent(t *testing.T) {
	const voters, votesEach = 8, 500
	tl := NewTally()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for v := range voters {
		wg.Go(func() {
			<-start
			for i := range votesEach {
				if (v+i)%2 == 0 {
					tl.Vote("yes")
				} else {
					tl.Vote("no")
				}
				_ = tl.Count("yes") // readers and writers at the same time
			}
		})
	}
	close(start) // release all voters at once
	wg.Wait()

	yes, no := tl.Count("yes"), tl.Count("no")
	if yes != voters*votesEach/2 || no != voters*votesEach/2 {
		t.Errorf("after %d votes: yes=%d no=%d, want %d each (votes were lost)",
			voters*votesEach, yes, no, voters*votesEach/2)
	}
}
