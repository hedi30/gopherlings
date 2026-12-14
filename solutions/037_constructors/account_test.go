package account

import "testing"

func TestNewAccountValid(t *testing.T) {
	a, err := NewAccount("ada", 10)
	if err != nil {
		t.Fatalf("NewAccount(\"ada\", 10) returned error %v, want nil", err)
	}
	if a.Owner() != "ada" || a.Balance() != 10 {
		t.Errorf("got owner %q balance %d, want \"ada\" 10", a.Owner(), a.Balance())
	}
	if _, err := NewAccount("bob", 0); err != nil {
		t.Errorf("NewAccount(\"bob\", 0) returned error %v; zero is a valid initial balance", err)
	}
}

func TestNewAccountInvalid(t *testing.T) {
	tests := []struct {
		owner   string
		initial int
	}{
		{"", 10},
		{"ada", -1},
		{"", -1},
	}
	for _, tt := range tests {
		a, err := NewAccount(tt.owner, tt.initial)
		if err == nil {
			t.Errorf("NewAccount(%q, %d) returned no error, want one", tt.owner, tt.initial)
		}
		if a != nil {
			t.Errorf("NewAccount(%q, %d) returned a non-nil account alongside the error; return nil", tt.owner, tt.initial)
		}
	}
}

func TestDeposit(t *testing.T) {
	a, _ := NewAccount("ada", 0)
	if a == nil {
		t.Fatal("NewAccount(\"ada\", 0) returned nil")
	}
	if err := a.Deposit(5); err != nil {
		t.Fatalf("Deposit(5) returned error %v", err)
	}
	for _, bad := range []int{0, -3} {
		if err := a.Deposit(bad); err == nil {
			t.Errorf("Deposit(%d) returned no error, want one", bad)
		}
	}
	if got := a.Balance(); got != 5 {
		t.Errorf("Balance() = %d, want 5 (bad deposits must not change it)", got)
	}
}
