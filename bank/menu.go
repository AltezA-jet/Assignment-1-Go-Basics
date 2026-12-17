package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
func readLine(reader *bufio.Reader) string {
	for {
		line, err := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line != "" || err != nil {
			return line
		}
	}
}

func RunMenu(){
	reader := bufio.NewReader(os.Stdin)
	account := &BankAccount{
    AccountNumber: "1412412",
    HolderName:    "Temujin",
    Balance:       0,
	}
	for{
		fmt.Println("1 Deposit, 2 Withdraw, 3 Balance, 4 Transaction history, 0 Back")
			fmt.Print("> ")
			num, err := strconv.Atoi(readLine(reader))
			if err!= nil{
				fmt.Println("ERROR: invalid input")
				continue
			}
			if num==1{
				fmt.Print("Enter deposit amount: ")
				amount, err := strconv.ParseFloat(readLine(reader), 64)
				if err != nil {
					fmt.Println("ERROR: invalid amount")
					continue
				}
				if err := account.Deposit(amount); err != nil {
					fmt.Println("ERROR:", err)
				} else {
					fmt.Println("Deposit successful!")
				}

			}else if num==2{
				fmt.Print("Enter withdrawal amount: ")
				amount, err := strconv.ParseFloat(readLine(reader), 64)
				if err != nil {
					fmt.Println("ERROR: invalid amount")
					continue
				}

				if err := account.Withdraw(amount); err != nil {
					fmt.Println("ERROR:", err)
				} else {
					fmt.Println("Withdrawal successful!")
				}
			}else if num==3{
				fmt.Printf("Balance: %.2f\n", account.GetBalance())
			}else if num==4{
				fmt.Println("Transaction History")
				account.TransactionHistory()
			}else if num==0{
				return
			}else{
				fmt.Println("ERROR: invalid menu choice")
			}
		}
}