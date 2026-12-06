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

	// the parse flag shows the tree of every expression in a file
	if len(os.Args) > 1 && os.Args[1] == "--parse" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: ./run --parse <file>")
			os.Exit(1)
		}
		parseFile(os.Args[2])
		return
	}

	// the eval flag shows the value of every expression in a file
	if len(os.Args) > 1 && os.Args[1] == "--eval" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: ./run --eval <file>")
			os.Exit(1)
		}
		evalFile(os.Args[2])
		return
	}

	// no arguments means the user wants to type code line by line
	if len(os.Args) == 1 {
		runRepl()
		return
	}

	// anything else is a path to a program to run
	runFile(os.Args[1])
}

// readSource loads a file, or stops the program if it cannot be read
func readSource(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not read file:", err)
		os.Exit(1)
	}
	return string(content)
}

func tokenizeFile(path string) {
	scanner := NewScanner(readSource(path))
	tokens := scanner.ScanTokens()

	// a rejected file prints nothing on stdout
	if scanner.HadError {
		os.Exit(65)
	}

	for _, token := range tokens {
		fmt.Println(token)
	}
}

func parseFile(path string) {
	scanner := NewScanner(readSource(path))
	tokens := scanner.ScanTokens()

	// a file with bad characters is rejected before parsing
	if scanner.HadError {
		os.Exit(65)
	}

	parser := NewParser(tokens)
	program := parser.Parse()

	// the messages are already on stderr, and stdout stays empty
	if parser.HadError {
		os.Exit(65)
	}

	printTree(program)
}

// evalFile runs every expression in order and prints each value.
// A runtime error stops the run, but what was printed before it stays.
func evalFile(path string) {
	scanner := NewScanner(readSource(path))
	tokens := scanner.ScanTokens()

	// a file with bad characters is rejected before parsing
	if scanner.HadError {
		os.Exit(65)
	}

	parser := NewParser(tokens)
	program := parser.Parse()

	// a file that does not parse is rejected before anything runs
	if parser.HadError {
		os.Exit(65)
	}

	interpreter := NewInterpreter()
	for _, expr := range program.Expressions {
		value, err := interpreter.Evaluate(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(70)
		}
		fmt.Println(stringify(value))
	}
}

// printTree prints nothing at all for a file with no expressions
func printTree(program Program) {
	if len(program.Expressions) > 0 {
		fmt.Println(PrintAst(program))
	}
}

// runFile runs a whole program. Nothing runs if the file has a syntax error.
func runFile(path string) {
	scanner := NewScanner(readSource(path))
	tokens := scanner.ScanTokens()

	// a file with bad characters is rejected before parsing
	if scanner.HadError {
		os.Exit(65)
	}

	parser := NewParser(tokens)
	statements := parser.ParseProgram()

	// a file that does not parse is rejected before anything runs
	if parser.HadError {
		os.Exit(65)
	}

	interpreter := NewInterpreter()
	for _, stmt := range statements {
		if err := interpreter.Execute(stmt); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(70)
		}
	}
}
