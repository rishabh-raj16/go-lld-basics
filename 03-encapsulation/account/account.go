package account

// Account is exported (capitalized), so other packages can use it.
// balance is unexported (lowercase), so only this package can touch it.
type Account struct {
	Owner   string
	balance float64
}

// TODO: add a constructor and methods (Deposit, Withdraw, Balance)
