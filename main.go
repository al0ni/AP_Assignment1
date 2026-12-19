package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/al0ni/assignment1/bank"
	"github.com/al0ni/assignment1/company"
	"github.com/al0ni/assignment1/library"
	"github.com/al0ni/assignment1/shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(scanner.Text())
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

func showResult(err error, message string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(message)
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
			showResult(err, "Book added.")

		case "2":
			id := readLine("ID: ")
			err := bookLibrary.BorrowBook(id)
			showResult(err, "Book borrowed.")

		case "3":
			id := readLine("ID: ")
			err := bookLibrary.ReturnBook(id)
			showResult(err, "Book returned.")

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
	var amount float64
	_, err := fmt.Sscanln(input, &amount)
	if err != nil {
		return 0
	}
	return amount
}

func showBankResult(err error, balance float64) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Balance: %.2f\n", balance)
	}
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
			showBankResult(err, account.GetBalance())

		case "2":
			amount := readAmount()
			err := account.Withdraw(amount)
			showBankResult(err, account.GetBalance())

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
