package counter

import (
	"reflect"
	"testing"
)

func TestInc(t *testing.T) {
	var c Counter
	for range 3 {
		c.Inc()
	}
	if got := c.Value(); got != 3 {
		t.Errorf("after 3 calls to Inc, Value() = %d, want 3", got)
	}
}

func TestReset(t *testing.T) {
	var c Counter
	c.Inc()
	c.Reset()
	if got := c.Value(); got != 0 {
		t.Errorf("after Reset, Value() = %d, want 0", got)
	}
	c.Inc()
	if got := c.Value(); got != 1 {
		t.Errorf("after Reset and Inc, Value() = %d, want 1", got)
	}
}

func TestReceiversNotMixed(t *testing.T) {
	// The method set of the value type Counter only contains methods with
	// value receivers. If all methods use *Counter, it is empty.
	if n := reflect.TypeFor[Counter]().NumMethod(); n != 0 {
		t.Errorf("Counter has %d method(s) with a value receiver; give every method a pointer receiver (*Counter)", n)
	}
}
