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

func validAmount(amount float64) bool {
	return amount > 0 && amount <= math.MaxFloat64
}

func (account *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("enter a valid positive amount")
	}

	newBalance := account.Balance + amount
	if newBalance > math.MaxFloat64 {
		return fmt.Errorf("amount too large")
	}
	account.Balance = newBalance
	transaction := fmt.Sprintf("Deposit: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("enter a valid positive amount")
	}

	if amount > account.Balance {
		return fmt.Errorf("not enough money")
	}
	account.Balance = account.Balance - amount
	transaction := fmt.Sprintf("Withdraw: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account BankAccount) GetBalance() float64 {
	return account.Balance
}
