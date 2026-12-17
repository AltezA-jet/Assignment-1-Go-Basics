package bank

import "fmt"

type BankAccount struct{
	AccountNumber string
	HolderName string
	Balance float64
	Transactions  []Transaction
}
type Transaction struct {
    Type string
	Amount float64
}



func (b *BankAccount) Deposit(amount float64) error {
	if amount<=0{
		return fmt.Errorf("Invalid amount of transaction")
	}
	b.Balance+=amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Deposit",
		Amount: amount,
	})
	return  nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount<=0{
		return fmt.Errorf("Invalid withdrawal amount")
	}
	if amount>b.Balance{
		return fmt.Errorf("not enough balance")
	}
	b.Balance-=amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Withdraw",
		Amount: amount,
	})
	return  nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) TransactionHistory(){
	for _, t := range b.Transactions{
		fmt.Printf("%s: %.2f\n", t.Type, t.Amount)
	}
	fmt.Println(b.GetBalance())
}

