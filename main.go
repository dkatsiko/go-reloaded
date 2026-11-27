package main

import (
    "fmt"
    "os"
    "go-reloaded/internal"
)

func main() {
    inputName := os.Args[1]
    outputName := os.Args[2]
    text, err := readFile(inputName)
    if err != nil {
        fmt.Println("Error: input file", inputName, "does not exist")
        os.Exit(1)
    }
    result := (internal.ProcessTags(text))
    
    err = os.WriteFile(outputName, []byte(result), 0644 ) //Για να μπορεί ο ιδιοκτήτης να διαβάζει και να τροποποιεί το αρχείο, ενώ οι υπόλοιποι χρήστες να μπορούν μόνο να το διαβάζουν.
    if err != nil {
        fmt.Println("Error writing output file", err)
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

