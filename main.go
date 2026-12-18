package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/al0ni/assignment1/bank"
	"github.com/al0ni/assignment1/company"
	"github.com/al0ni/assignment1/library"
	"github.com/al0ni/assignment1/shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	ok := scanner.Scan()
	if !ok {
		os.Exit(0)
	}
	line := scanner.Text()
	return strings.TrimSpace(line)
}

func main() {
	bookLibrary := library.NewLibrary()
	account := bank.BankAccount{}
	account.AccountNumber = "A1"
	account.HolderName = "Alua Rakhimzhanova"

	for {
		fmt.Println(`=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit`)
		choice := readLine("> ")
		switch choice {
		case "1":
			libraryMenu(bookLibrary)

		case "2":
			shapes.ShowShapes()

		case "3":
			company.ShowEmployees()

		case "4":
			bankMenu(&account)

		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func libraryMenu(bookLibrary *library.Library) {
	for {
		fmt.Println(`=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back`)
		choice := readLine("> ")
		switch choice {
		case "1":
			book := library.Book{}
			book.ID = readLine("ID: ")
			book.Title = readLine("Title: ")
			book.Author = readLine("Author: ")
			err := bookLibrary.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			id := readLine("ID: ")
			err := bookLibrary.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			id := readLine("ID: ")
			err := bookLibrary.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			available := bookLibrary.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range available {
				fmt.Println(book.ID + ": " + book.Title + " by " + book.Author)
			}

		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readAmount() float64 {
	input := readLine("Amount: ")
	amount, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0
	}
	return amount
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println(`=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back`)
		choice := readLine("> ")
		switch choice {
		case "1":
			amount := readAmount()
			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Balance: %.2f\n", account.GetBalance())
			}

		case "2":
			amount := readAmount()
			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Balance: %.2f\n", account.GetBalance())
			}

		case "3":
			balance := account.GetBalance()
			fmt.Printf("Balance: %.2f\n", balance)

		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for _, transaction := range account.Transactions {
				fmt.Println(transaction)
			}

		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
