// t.Run(name, func(t *testing.T) { ... }) starts a SUBTEST. Each table
// case becomes its own named test, which gives you:
//
//   - isolation: t.Fatalf inside a subtest only stops THAT case, and the
//     other cases still run and report;
//   - names in the output: --- FAIL: TestParseSize/negative
//   - targeting: go test -run 'TestParseSize/negative' ./exercises/069_subtests
//     (spaces in names become underscores: "unit only" -> unit_only)
//   - t.Parallel() per case, if you ever need it.
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {   // note: a NEW t shadows the outer one
//			...
//		})
//	}
//
// (Since Go 1.22 each loop iteration has its own tc, so closures and
// t.Parallel() are safe. Old code has `tc := tc` lines; you can delete them.)
//
// In size_test.go the cases share one loop, and the first t.Fatalf stops
// all of them. Wrap each case in a subtest named tc.name. Inside a
// subtest, `continue` doesn't make sense anymore - what replaces it?
// checkName (in meta_test.go) checks that you did. Once the cases run
// separately, one of them will point at a real bug in ParseSize. Fix that too.

package size

import (
	"errors"
	"strconv"
	"strings"
)

var units = map[string]int64{"": 1, "K": 1 << 10, "M": 1 << 20, "G": 1 << 30}

// ParseSize parses sizes like "512", "4K", "2M" or "1G" (powers of 1024)
// into a number of bytes. Negative sizes, unknown units and missing
// numbers are errors.
func ParseSize(s string) (int64, error) {
	num := strings.TrimRight(s, "KMG")
	unit := s[len(num):]
	mult, ok := units[unit]
	if !ok {
		return 0, errors.New("size: bad unit in " + strconv.Quote(s))
	}
	n, err := strconv.ParseInt(num, 10, 64)
	if err != nil {
		return 0, errors.New("size: bad number in " + strconv.Quote(s))
	}
	if n < 0 {
		return 0, errors.New("size: negative size " + strconv.Quote(s))
	}
	return n * mult, nil
}
