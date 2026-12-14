// Go has no constructors. By convention, a package offers a plain function
// called NewThing that builds a valid Thing (Rust folks: think `Thing::new`):
//
//	func NewServer(addr string) (*Server, error) { ... }
//
// Constructors are where you VALIDATE. Combined with unexported (lowercase)
// fields, they mean other packages cannot build an invalid value by hand.
// Code outside this package can't write Account{balance: -5}. It must go
// through NewAccount, so NewAccount must refuse bad input.
//
// Validation failures come back as an `error`, Go's version of Result's
// Err side. You'll get a whole chapter on errors later. For now:
//
//	return nil, errors.New("something is wrong") // failure
//	return &Account{...}, nil                    // success
//
// Returning *Account (a pointer) is typical when the value has methods
// that mutate it.
//
// The tests describe the rules. Make NewAccount and Deposit enforce them.

package account

import "errors"

// Account is a bank account. Create one with NewAccount.
type Account struct {
	owner   string
	balance int
}

// NewAccount opens an account for owner with an initial balance.
// It fails if owner is empty or initial is negative.
func NewAccount(owner string, initial int) (*Account, error) {
	if owner == "" {
		return nil, errors.New("account: owner must not be empty")
	}
	if initial < 0 {
		return nil, errors.New("account: initial balance must not be negative")
	}
	return &Account{owner: owner, balance: initial}, nil
}

// Owner returns the account owner's name.
func (a *Account) Owner() string { return a.owner }

// Balance returns the current balance.
func (a *Account) Balance() int { return a.balance }

// Deposit adds amount to the balance. amount must be positive.
func (a *Account) Deposit(amount int) error {
	if amount <= 0 {
		return errors.New("account: deposit must be positive")
	}
	a.balance += amount
	return nil
}
