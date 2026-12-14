package wallet

import (
	"errors"
	"testing"
)

// assertEqual reports a failure (without stopping the test) if got != want.
func assertEqual[T comparable](t testing.TB, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// assertNoError stops the test if err is not nil.
func assertNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// assertErrorIs reports a failure unless err is target or wraps it.
// (Remember package errors: == is not enough for wrapped errors.)
func assertErrorIs(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("got error %v, want %v", err, target)
	}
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
