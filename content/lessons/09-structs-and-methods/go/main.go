package main

import "fmt"

// Account is a bank account with its history.
type Account struct {
	owner    string
	balance  int
	deposits []int
}

// NewAccount does what a constructor does in Java.
func NewAccount(owner string) *Account {
	return &Account{owner: owner}
}

// Deposit has a receiver, a, where Java has this.
func (a *Account) Deposit(amount int) {
	a.balance += amount
	a.deposits = append(a.deposits, amount)
}

func (a *Account) PrintStatement() {
	fmt.Println("Account of", a.owner)
	for _, amount := range a.deposits {
		fmt.Println("  deposit", amount)
	}
	fmt.Println("  balance", a.balance)
}

func main() {
	account := NewAccount("Dewi")
	account.Deposit(120)
	account.Deposit(30)
	account.PrintStatement()
}
