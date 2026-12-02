package main

import (
	"bufio"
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

	// no arguments means the user wants to type code line by line
	if len(os.Args) == 1 {
		runRepl()
		return
	}

	// keeps the setup test passing for now
	fmt.Println("Lab 0 Complete")
}

// runRepl reads one line at a time and prints its tokens
func runRepl() {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		// stop when the input ends, like pressing Ctrl+D
		if !reader.Scan() {
			fmt.Println()
			return
		}

		// every line is scanned fresh so a bad line cannot affect the next one
		scanner := NewScanner(reader.Text())

		for _, token := range scanner.ScanTokens() {
			fmt.Println(token)
		}
	}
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
