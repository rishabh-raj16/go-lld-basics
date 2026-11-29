package main

import (
	"fmt"

	"go-lld-basics/03-encapsulation/account"
)

// Encapsulation
func main() {
	a := account.Account{Owner: "me"}
	fmt.Println("Encapsulation:", a.Owner)
	// a.balance = 100 // won't compile: balance is unexported
	// TODO: use the account package's methods here
}
