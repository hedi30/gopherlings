package size

import "testing"

var sizeTests = []struct {
	name    string
	in      string
	want    int64
	wantErr bool
}{
	{"plain bytes", "512", 512, false},
	{"negative", "-1K", 0, true},
	{"kilobytes", "4K", 4 << 10, false},
	{"megabytes", "2M", 2 << 20, false},
	{"gigabytes", "1G", 1 << 30, false},
	{"empty", "", 0, true},
	{"unit only", "K", 0, true},
	{"two units", "1KK", 0, true},
	{"unknown unit", "12X", 0, true},
}

func TestParseSize(t *testing.T) {
	for _, tc := range sizeTests {
		// TODO: run each case in its own subtest named tc.name.
		checkName(t, tc.name)
		got, err := ParseSize(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("ParseSize(%q) = %d, nil; want an error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseSize(%q) returned error %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseSize(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
