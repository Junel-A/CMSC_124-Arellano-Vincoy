package main

import (
	"fmt"
	"os"
)

func main() {
	// the tokenize flag shows the tokens of a file
	if len(os.Args) > 1 && os.Args[1] == "--tokenize" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: ./run --tokenize <file>")
			os.Exit(1)
		}
		tokenizeFile(os.Args[2])
		return
	}

	// keeps the setup test passing for now
	fmt.Println("Lab 0 Complete")
}

func tokenizeFile(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not read file:", err)
		os.Exit(1)
	}

	scanner := NewScanner(string(content))

	for _, token := range scanner.ScanTokens() {
		fmt.Println(token)
	}
}
