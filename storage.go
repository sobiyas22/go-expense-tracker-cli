package main

import (
	"encoding/json"
	"os"
)

const storageFile = "expenses.json"

func LoadExpenses() ([]Expense, error) {
	if _, err := os.Stat(storageFile); os.IsNotExist(err) {
		return []Expense{}, nil
	}

	data, err := os.ReadFile(storageFile)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []Expense{}, nil
	}

	var expenses []Expense
	err = json.Unmarshal(data, &expenses)
	if err != nil {
		return nil, err
	}

	return expenses, nil
}

func SaveExpenses(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(storageFile, data, 0644)
}
