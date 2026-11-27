package main

import (
    "fmt"
    "os"
)


func main() {
    inputName := os.Args[1]
    text, err := readFile(inputName)
    fmt.Println(text, err)
}

func readFile(name string) (string, error) {
    data, err := os.ReadFile(name)
    if err != nil {
        return "", err
    }
    return string(data), nil
}

