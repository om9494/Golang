package main

import (
	"fmt"
	"os"
	"strconv"
)

func loadBalance() (int, error) {
	data, err := os.ReadFile(balanceFile)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(string(data))
}

func saveBalance(balance int) error {
	return os.WriteFile(balanceFile, []byte(strconv.Itoa(balance)), 0644)
}

const balanceFile = "balance.txt"

func main() {
	fmt.Println("Welcome to the bank")
	balance, err := loadBalance()
	if err != nil {
		fmt.Println("Could not load balance:", err)
		return
	}

	for {
		fmt.Println("\nChoose an option:")
		fmt.Println("1. Deposit money")
		fmt.Println("2. Withdraw money")
		fmt.Println("3. Check balance")
		fmt.Println("4. Exit")

		var choice int
		if _, err := fmt.Scan(&choice); err != nil {
			return
		}

		switch choice {
		case 1:
			fmt.Println("Enter the amount to deposit:")
			var amount int
			if _, err := fmt.Scan(&amount); err != nil {
				return
			}
			balance += amount
			if err := saveBalance(balance); err != nil {
				fmt.Println("Could not save balance:", err)
				return
			}
			fmt.Println("Deposit successful")

		case 2:
			fmt.Println("Enter the amount to withdraw:")
			var amount int
			if _, err := fmt.Scan(&amount); err != nil {
				return
			}
			if amount > balance {
				fmt.Println("Not enough money")
			} else {
				balance -= amount
				if err := saveBalance(balance); err != nil {
					fmt.Println("Could not save balance:", err)
					return
				}
				fmt.Println("Withdrawal successful")
			}

		case 3:
			fmt.Println("Current bank balance:", balance)

		case 4:
			fmt.Println("Goodbye")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
