package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	err := InitExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		return
	}

	fmt.Println("Expense Tracker CLI")

	for {
		showMenu()
		choice := getChoice()

		switch choice {
		case 1:
			AddExpense()
		case 2:
			ListExpenses()
		case 3:
			DeleteExpense()
		case 4:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Try again.")
		}

		fmt.Print("\nPress Enter to continue...")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

func showMenu() {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 30))
	fmt.Println("1. Add Expense")
	fmt.Println("2. List Expenses")
	fmt.Println("3. Delete Expense")
	fmt.Println("4. Exit")
	fmt.Println(strings.Repeat("=", 30))
}

func getChoice() int {
	fmt.Print("Choice: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	choice, err := strconv.Atoi(input)
	if err != nil {
		return 0
	}
	return choice
}
