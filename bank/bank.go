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
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	if amount <= 0 {
		return fmt.Errorf("enter a valid positive amount")
	}
	newBalance := account.Balance + amount
	if math.IsInf(newBalance, 1) {
		return fmt.Errorf("amount too large")
	}
	account.Balance = newBalance
	transaction := fmt.Sprintf("Deposit: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	if amount <= 0 {
		return fmt.Errorf("enter a valid positive amount")
	}
	if amount > account.Balance {
		return fmt.Errorf("not enough money")
	}
	account.Balance -= amount
	transaction := fmt.Sprintf("Withdraw: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account BankAccount) GetBalance() float64 {
	return account.Balance
}
