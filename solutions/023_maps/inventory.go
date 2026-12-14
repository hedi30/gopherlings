// A map is Go's built-in hash table, written map[KeyType]ValueType.
//
//	ages := map[string]int{"ada": 36, "linus": 54}
//	ages["grace"] = 85     // insert, or overwrite
//	delete(ages, "linus")  // remove (a no-op if the key is missing)
//	len(ages)              // number of entries
//
// Reading a missing key does NOT panic and does not return an error: you
// simply get the value type's zero value. So ages["nobody"] is 0... but is
// that "aged zero" or "not in the map"? The "comma ok" form tells you:
//
//	age, ok := ages["nobody"]        // age == 0, ok == false
//	if _, ok := ages["ada"]; ok {    // just checking for presence
//		...
//	}
//
// (Rust's HashMap::get returns an Option; Go gives you value + bool.)
//
// Because missing keys read as zero, `m[k]++` and `m[k] += n` work even
// for new keys - handy for counting. But careful: they also INSERT the key.
//
// Fix Status and Sell so the tests pass.

package inventory

import "fmt"

// Status describes item: "unknown item" if it is not in stock at all,
// "sold out" if its count is 0, and "in stock: N" otherwise.
func Status(stock map[string]int, item string) string {
	n, ok := stock[item]
	if !ok {
		return "unknown item"
	}
	if n == 0 {
		return "sold out"
	}
	return fmt.Sprintf("in stock: %d", n)
}

// Sell takes one item out of stock and reports whether that worked. Selling
// an unknown or sold-out item returns false and must not change the map:
// no new keys, and no negative counts.
func Sell(stock map[string]int, item string) bool {
	if stock[item] <= 0 {
		return false
	}
	stock[item]--
	return true
}
