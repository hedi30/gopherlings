package once

import (
	"sync"
	"testing"
)

// This test must stay first: it checks that nothing was loaded eagerly.
func TestLazy(t *testing.T) {
	if n := loads.Load(); n != 0 {
		t.Fatalf("config was loaded %d time(s) before anyone called Config; keep it lazy", n)
	}
}

func TestConfigConcurrent(t *testing.T) {
	const callers = 64
	start := make(chan struct{})
	regions := make([]string, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			<-start
			regions[i] = Config()["region"]
		})
	}
	close(start) // everyone calls Config at the same moment
	wg.Wait()

	for i, r := range regions {
		if r != "eu-west" {
			t.Fatalf("caller %d got region %q, want %q", i, r, "eu-west")
		}
	}
	if n := loads.Load(); n != 1 {
		t.Errorf("loadConfig ran %d times, want exactly 1", n)
	}
	if got := Config()["mode"]; got != "fast" {
		t.Errorf("Config()[mode] = %q, want %q", got, "fast")
	}
}
