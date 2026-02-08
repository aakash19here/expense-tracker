package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

type Expense struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type Expenses struct {
	Expenses []Expense `json:"expenses"`
}

func main() {
	// os.Args holds the command line arguments
	// If the user just runs "main.go" with no arguments, remind them how to use it
	if len(os.Args) < 2 {
		fmt.Println("Expected 'add' or 'list' subcommands")
		os.Exit(1)
	}

	// look at the second argument (index 1) to see what they want to do
	switch os.Args[1] {

	case "list":
		// Call your function to list expenses
		listExpenses()

	case "add":
		// We expect 4 arguments total: [program, "add", name, amount]
		if len(os.Args) < 4 {
			fmt.Println("Usage: add <name> <amount>")
			os.Exit(1)
		}

		name := os.Args[2]
		// Convert string "50" to float 50.0
		amount, err := strconv.ParseFloat(os.Args[3], 64)
		if err != nil {
			fmt.Println("Error: Amount must be a number")
			os.Exit(1)
		}

		addExpense(name, amount)

	default:
		fmt.Println("expected 'add' or 'list' subcommands")
		os.Exit(1)
	}
}

// --- YOUR WORK GOES BELOW HERE ---

func listExpenses() {
	filename := "expenses.json"
	byteValues, err := os.ReadFile(filename)

	if err != nil {
		fmt.Printf("Something went wrong while reading the file")
	}

	var expenses Expenses

	err = json.Unmarshal(byteValues, &expenses)

	if err != nil {
		fmt.Printf("Something went wrong while unmarshelling the file")
	}

	for i := 0; i < len(expenses.Expenses); i++ {
		e := expenses.Expenses[i]
		fmt.Printf("ID: %d | Item: %s | Cost: %.2f\n", e.ID, e.Name, e.Amount)
	}

	// TODO:
	// 1. Read the "expenses.json" file (look up 'os.ReadFile')
	// 2. Unmarshal the JSON into a slice of Expenses ([]Expense)
	// 3. Loop through the slice and print them nicely
	//    Hint: fmt.Printf("ID: %d | Item: %s | Cost: %.2f\n", e.ID, e.Name, e.Amount)
}

func addExpense(name string, amount float64) {
	filename := "expenses.json"
	_, err := os.Stat(filename)
	permissions := os.FileMode(0666)

	if err != nil {
		fmt.Printf("File does not exist creating it...\n")
		file, err := os.OpenFile(filename, os.O_CREATE, permissions)

		if err != nil {
			fmt.Printf("Something went wrong while creating the file")
			os.Exit(1)
		}

		fmt.Printf("File is %v", file)
	}

	jsonFile, err := os.Open(filename)

	if err != nil {
		fmt.Println(err)
	}

	defer jsonFile.Close()

	var expenses Expenses

	byteValue, err := io.ReadAll(jsonFile)

	err = json.Unmarshal(byteValue, &expenses)

	if err != nil {
		fmt.Println("Error decoding json", err)
	}

	newExpense := Expense{
		ID:     len(expenses.Expenses) + 1,
		Name:   name,
		Amount: amount,
	}

	expenses.Expenses = append(expenses.Expenses, newExpense)

	jsonData, err := json.MarshalIndent(expenses, "", "")

	if err != nil {
		fmt.Printf("Error updating the json")
		os.Exit(1)
	}

	err = os.WriteFile(filename, jsonData, permissions)

	if err != nil {
		fmt.Printf("Error appending the json to the array")
	}

	fmt.Printf("Expenses are %v \n", expenses)

	// TODO:
	// 1. Read the existing "expenses.json" file
	// 2. Decode it into a slice (handle the error if the file is empty/doesn't exist yet)
	// 3. Create a new Expense struct { ID: len(slice)+1, Name: name, Amount: amount }
	// 4. Append it to the slice
	// 5. Write the slice back to "expenses.json" (look up 'json.Marshal' and 'os.WriteFile')
	fmt.Printf("Added: %s for %.2f\n", name, amount)
}
