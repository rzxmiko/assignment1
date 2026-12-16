package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(number string, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       0,
		Transactions:  make([]string, 0),
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposited: %.2f", amount))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount must be positive")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", b.Balance)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: %.2f", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
