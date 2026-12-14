// A receiver is a parameter, and parameters are passed by value. So a
// method with a VALUE receiver works on a copy:
//
//	func (c Counter) Inc()  { c.n++ } // increments a copy, then drops it
//	func (c *Counter) Inc() { c.n++ } // increments the caller's Counter
//
// Go automatically takes the address for you: if c is a variable, c.Inc()
// means (&c).Inc(). No `&mut self` ceremony as in Rust.
//
// Which kind should you pick?
//   - pointer receiver if the method mutates, or the struct is big, or it
//     holds something that must not be copied (like a sync.Mutex).
//   - value receiver for small immutable values (time.Time, a Point).
//   - and the common style rule: DON'T MIX. If any method needs a pointer
//     receiver, give all of the type's methods pointer receivers. Mixed
//     method sets confuse readers and make interface satisfaction subtle
//     (you'll see why in the interfaces chapter).
//
// The tests check that Inc and Reset really change the counter, and also
// that Counter follows the "don't mix" rule.

package counter

// Counter counts things. Its zero value is ready to use.
type Counter struct {
	n int
}

// Inc adds one to the counter.
func (c *Counter) Inc() {
	c.n++
}

// Reset sets the counter back to zero.
func (c *Counter) Reset() {
	c.n = 0
}

// Value reports the current count.
func (c *Counter) Value() int {
	return c.n
}
