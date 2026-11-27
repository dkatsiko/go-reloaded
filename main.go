package main

import (
    "fmt"
    "os"
    "go-reloaded/internal"
)

func main() {
    inputName := os.Args[1]
    text, err := readFile(inputName)
    if err != nil {
        fmt.Println("Error: input file", inputName, "does not exist")
        os.Exit(1)
    }
    fmt.Println(internal.ProcessTags(text))
}

func readFile(name string) (string, error) {
    data, err := os.ReadFile(name)
    if err != nil {
        return "", err
    }
    return string(data), nil
}

