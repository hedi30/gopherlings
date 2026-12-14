package inventory

import (
	"maps"
	"testing"
)

func TestStatus(t *testing.T) {
	stock := map[string]int{"apple": 3, "pear": 0}
	tests := []struct{ item, want string }{
		{"apple", "in stock: 3"},
		{"pear", "sold out"},
		{"kiwi", "unknown item"},
	}
	for _, tt := range tests {
		if got := Status(stock, tt.item); got != tt.want {
			t.Errorf("Status(%v, %q) = %q, want %q", stock, tt.item, got, tt.want)
		}
	}
}

func TestSell(t *testing.T) {
	stock := map[string]int{"apple": 2, "pear": 0}

	for i := range 2 {
		if !Sell(stock, "apple") {
			t.Fatalf("Sell apple #%d returned false, want true", i+1)
		}
	}
	if Sell(stock, "apple") {
		t.Errorf("Sell(apple) with 0 left returned true, want false")
	}
	if Sell(stock, "pear") {
		t.Errorf("Sell(pear) with 0 left returned true, want false")
	}
	if Sell(stock, "kiwi") {
		t.Errorf("Sell(kiwi) returned true for an unknown item")
	}
	want := map[string]int{"apple": 0, "pear": 0}
	if !maps.Equal(stock, want) {
		t.Errorf("after selling, stock = %v, want %v", stock, want)
	}
}
