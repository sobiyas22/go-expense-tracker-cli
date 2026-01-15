package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Expense struct {
	ID          int     `json:"id"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Date        string  `json:"date"`
}

var expenses []Expense
var nextID = 1

// InitExpenses loads expenses from storage
func InitExpenses() error {
	var err error
	expenses, err = LoadExpenses()
	if err != nil {
		return err
	}

	// Find the highest ID
	for _, exp := range expenses {
		if exp.ID >= nextID {
			nextID = exp.ID + 1
		}
	}

	return nil
}

// AddExpense creates a new expense
func AddExpense() {
	fmt.Println()
	fmt.Println("--- Add Expense ---")

	// Get description
	fmt.Print("Description: ")
	reader := bufio.NewReader(os.Stdin)
	description, _ := reader.ReadString('\n')
	description = strings.TrimSpace(description)

	if description == "" {
		fmt.Println("Description cannot be empty.")
		return
	}

	// Get amount
	fmt.Print("Amount ($): ")
	amountStr, _ := reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		fmt.Println("Invalid amount.")
		return
	}

	// Create expense
	expense := Expense{
		ID:          nextID,
		Description: description,
		Amount:      amount,
		Date:        time.Now().Format("2006-01-02"),
	}
	nextID++

	expenses = append(expenses, expense)

	// Save
	err = SaveExpenses(expenses)
	if err != nil {
		fmt.Println("Error saving:", err)
		return
	}

	fmt.Printf("Expense added. (ID: %d)\n", expense.ID)
}

// ListExpenses displays all expenses
func ListExpenses() {
	if len(expenses) == 0 {
		fmt.Println()
		fmt.Println("No expenses yet.")
		return
	}

	fmt.Println()
	fmt.Println("--- All Expenses ---")
	fmt.Printf("%-5s %-25s %-12s %-12s\n", "ID", "Description", "Amount", "Date")
	fmt.Println(strings.Repeat("-", 60))

	total := 0.0
	for _, exp := range expenses {
		fmt.Printf("%-5d %-25s $%-11.2f %-12s\n",
			exp.ID,
			exp.Description,
			exp.Amount,
			exp.Date)
		total += exp.Amount
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Total: $%.2f\n", total)
}

// DeleteExpense removes an expense by ID
func DeleteExpense() {
	if len(expenses) == 0 {
		fmt.Println()
		fmt.Println("No expenses to delete.")
		return
	}

	ListExpenses()

	fmt.Print("\nEnter ID to delete (0 to cancel): ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	id, err := strconv.Atoi(input)
	if err != nil || id == 0 {
		fmt.Println("Cancelled.")
		return
	}

	// Find and remove
	found := false
	for i, exp := range expenses {
		if exp.ID == id {
			expenses = append(expenses[:i], expenses[i+1:]...)
			SaveExpenses(expenses)
			fmt.Println("Deleted.")
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("❌ ID %d not found.\n", id)
	}
}
