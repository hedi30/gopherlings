// Real test files grow small HELPERS so each test reads like a story:
//
//	func assertEqual[T comparable](t testing.TB, got, want T) {
//		t.Helper()
//		...
//	}
//
// Three habits make helpers good:
//
//  1. Call t.Helper() first. Without it, a failure is reported at the
//     line INSIDE the helper ("helpers_test.go:12"), which is the same for
//     every caller and tells you nothing. With it, Go reports the line
//     of the CALLER, which is the line you actually want to look at.
//  2. Say what you got AND what you wanted, in that order:
//     "got 3, want 4". A message like "not equal" sends whoever sees it in
//     CI (maybe you, at 2am) off to add print statements.
//  3. Choose Errorf vs Fatalf on purpose. Errorf records the failure and
//     carries on, so you see every mismatch. Fatalf stops the test, which
//     is right when continuing is pointless (e.g. an unexpected error
//     means the result is garbage).
//
// Take testing.TB instead of *testing.T, and the helper also works in
// benchmarks (*testing.B) and fuzz targets.
//
// Wallet below is fine. In wallet_test.go, improve assertEqual and
// assertNoError and write assertErrorIs. meta_test.go checks your helpers
// by calling them with a spy instead of a real *testing.T.

package wallet

import (
	"errors"
	"fmt"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
)

// Wallet holds a balance in cents.
type Wallet struct{ balance int }

// Balance returns the current balance.
func (w *Wallet) Balance() int { return w.balance }

// Deposit adds amount to the wallet.
func (w *Wallet) Deposit(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("deposit %d: %w", amount, ErrInvalidAmount)
	}
	w.balance += amount
	return nil
}

// Withdraw takes amount out of the wallet.
func (w *Wallet) Withdraw(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw %d: %w", amount, ErrInvalidAmount)
	}
	if amount > w.balance {
		return fmt.Errorf("withdraw %d with balance %d: %w", amount, w.balance, ErrInsufficientFunds)
	}
	w.balance -= amount
	return nil
}
