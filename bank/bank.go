package bank

import (
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (account *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(account.Balance+amount, 1) {
		return fmt.Errorf("enter a valid positive amount")
	}
	account.Balance += amount
	account.Transactions = append(account.Transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) {
		return fmt.Errorf("enter a valid positive amount")
	}
	if amount > account.Balance {
		return fmt.Errorf("not enough money")
	}
	account.Balance -= amount
	account.Transactions = append(account.Transactions, fmt.Sprintf("Withdraw: %.2f", amount))
	return nil
}

func (account BankAccount) GetBalance() float64 {
	return account.Balance
}
