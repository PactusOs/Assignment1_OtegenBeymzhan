package bank

import (
	"errors"
	"fmt"
	"math"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewestBankAccount(number, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
	}
}
func checkAmount(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount>0 == error")
	}
	return nil
}
func (a *BankAccount) Deposit(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	if amount > a.Balance {
		return fmt.Errorf("No money! balance is %.2f, need %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdraw", Amount: amount})
	return nil
}
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
