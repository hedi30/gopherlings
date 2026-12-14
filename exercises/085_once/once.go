// Lazy initialisation ("build it the first time someone asks") looks easy:
//
//	if cache == nil {
//		cache = build()
//	}
//
// With goroutines it is a race: two callers can both see nil, both build,
// and one may read the variable while the other is writing it.
//
// sync.Once runs a function exactly once, no matter how many goroutines
// call it at the same time. Everyone else waits until that first call has
// finished, and then sees its results:
//
//	var once sync.Once
//	once.Do(func() { cache = build() })
//
// Since Go 1.21 there are handy wrappers that also hand back the result:
//
//	var getCache = sync.OnceValue(build)         // func() T
//	var getBoth  = sync.OnceValues(os.Hostname)  // func() (T, error)
//
// Each returns a function; call it as often as you like, build runs once.
// This is the Go cousin of Rust's OnceLock / LazyLock.
//
// This exercise runs with -race. Make Config safe for concurrent use while
// keeping it lazy: nothing may be loaded before the first call.

package once

import "sync/atomic"

// loads counts how many times loadConfig has run. The tests read it.
var loads atomic.Int32

// loadConfig pretends to read a config file. It is expensive: call it once.
func loadConfig() map[string]string {
	loads.Add(1)
	return map[string]string{"region": "eu-west", "mode": "fast"}
}

var config map[string]string

// Config returns the configuration, loading it on first use.
func Config() map[string]string {
	if config == nil {
		config = loadConfig()
	}
	return config
}
