package main

import (
	"fmt"
	"go-reloaded/internal"
	"os"
)

func main() {
	// 1. Έλεγχος ορισμάτων: πρόγραμμα + 2 αρχεία = 3 στοιχεία
	if len(os.Args) != 3 {
		fmt.Println("Error: expected 2 arguments")
		fmt.Println("Usage: go run . <input_file> <output_file>")
		os.Exit(1)
	}

	inputName := os.Args[1]
	outputName := os.Args[2]
	
	// 2. Το αρχείο εξόδου δεν πρέπει να υπάρχει ήδη
	if _, err := os.Stat(outputName); err == nil {
		fmt.Println("Error: output file", outputName, "already exists")
		os.Exit(1)
	}

	// 3. Διάβασμα του αρχείου εισόδου
	text, err := readFile(inputName)
	if err != nil {
		fmt.Println("Error: input file", inputName, "does not exist")
		os.Exit(1)
	}

	// 4. Το αρχείο εισόδου δεν πρέπει να είναι κενό
	if len(text) == 0 {
		fmt.Println("Error: input file", inputName, "is empty")
		os.Exit(1)
	}

	// 5. Επεξεργασία του κειμένου
	result := internal.ProcessLines(text)

	// 6. Εγγραφή του αρχείου εξόδου
	err = os.WriteFile(outputName, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error: cannot create output file", outputName)
		os.Exit(1)
	}
}

func readFile(name string) (string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
