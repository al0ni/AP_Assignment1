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

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func checkAmount(amount float64) error {
	positive := amount > 0
	if !positive {
		return fmt.Errorf("enter a valid positive amount")
	}
	if amount > math.MaxFloat64 {
		return fmt.Errorf("amount too large")
	}
	if amount != roundMoney(amount) {
		return fmt.Errorf("use at most two decimal places")
	}
	return nil
}

func (account *BankAccount) Deposit(amount float64) error {
	err := checkAmount(amount)
	if err != nil {
		return err
	}

	newBalance := roundMoney(account.Balance + amount)
	if newBalance > math.MaxFloat64 {
		return fmt.Errorf("amount too large")
	}
	account.Balance = newBalance
	transaction := fmt.Sprintf("Deposit: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	err := checkAmount(amount)
	if err != nil {
		return err
	}

	if amount > account.Balance {
		return fmt.Errorf("not enough money")
	}
	account.Balance = roundMoney(account.Balance - amount)
	transaction := fmt.Sprintf("Withdraw: %.2f", amount)
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account BankAccount) GetBalance() float64 {
	return account.Balance
}
