// select waits on several channel operations at once and runs whichever
// case is ready first (picking at random if several are ready):
//
//	select {
//	case v := <-a:
//		fmt.Println("from a", v)
//	case b <- 7:
//		fmt.Println("sent 7 to b")
//	default:
//		fmt.Println("nothing ready, don't block") // optional
//	}
//
// The random choice is on purpose: no case can starve the others. It also
// means your program must not depend on which case wins.
//
// A neat trick: a nil channel blocks forever, so a select case on a nil
// channel can never fire. Setting a channel variable to nil "switches off"
// its case.
//
// Why would you need that? A receive from a CLOSED channel is always ready
// (it returns the zero value, ok == false). A select that keeps listening
// to a closed channel will pick it again and again, spinning forever.
//
// Merge below has exactly that problem. Fix it.

package selectmerge

// Merge receives from a and b until BOTH are closed and returns every
// value it received, in arrival order. A nil a or b counts as "already done".
func Merge(a, b <-chan string) []string {
	var out []string
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				// a is closed and drained.
				a = nil
				continue
			}
			out = append(out, v)
		case v, ok := <-b:
			if !ok {
				// b is closed and drained.
				b = nil
				continue
			}
			out = append(out, v)
		}
	}
	return out
}
