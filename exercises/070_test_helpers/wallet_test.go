package wallet

import "testing"

// assertEqual reports a failure (without stopping the test) if got != want.
func assertEqual[T comparable](t testing.TB, got, want T) {
	if got != want {
		t.Errorf("values are not equal")
	}
}

// assertNoError stops the test if err is not nil.
func assertNoError(t testing.TB, err error) {
	if err != nil {
		t.Errorf("unexpected error")
	}
}

// assertErrorIs reports a failure unless err is target or wraps it.
// (Remember package errors: == is not enough for wrapped errors.)
func assertErrorIs(t testing.TB, err, target error) {
	// TODO
}

func TestWallet(t *testing.T) {
	w := &Wallet{}
	assertNoError(t, w.Deposit(100))
	assertNoError(t, w.Withdraw(30))
	assertEqual(t, w.Balance(), 70)

	assertErrorIs(t, w.Withdraw(500), ErrInsufficientFunds)
	assertEqual(t, w.Balance(), 70)

	assertErrorIs(t, w.Deposit(-5), ErrInvalidAmount)
	assertErrorIs(t, w.Withdraw(0), ErrInvalidAmount)
	assertEqual(t, w.Balance(), 70)
}
