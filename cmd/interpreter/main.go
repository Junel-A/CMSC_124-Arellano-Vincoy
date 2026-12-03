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

	// the parse flag shows the tree of every expression in a file
	if len(os.Args) > 1 && os.Args[1] == "--parse" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: ./run --parse <file>")
			os.Exit(1)
		}
		parseFile(os.Args[2])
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

// runRepl reads one line at a time and prints its tree
func runRepl() {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		// stop when the input ends, like pressing Ctrl+D
		if !reader.Scan() {
			// tell the user if the input stopped because of a read problem
			if err := reader.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Could not read input:", err)
			}
			fmt.Println()
			return
		}

		// every line is scanned fresh so a bad line cannot affect the next one
		scanner := NewScanner(reader.Text())
		tokens := scanner.ScanTokens()

		// the error is already on stderr
		if scanner.HadError {
			continue
		}

		// a blank line or a comment has nothing to parse
		if len(tokens) == 1 {
			continue
		}

		parser := NewParser(addMissingSemicolon(tokens))
		program := parser.Parse()

		// the messages are already on stderr, so just show the next prompt
		if parser.HadError {
			continue
		}

		printTree(program)
	}
}

// addMissingSemicolon lets the REPL skip typing the semicolon.
// It slips one in just before the EOF token if the line has none.
func addMissingSemicolon(tokens []Token) []Token {
	last := len(tokens) - 1
	if tokens[last-1].Type == SEMICOLON {
		return tokens
	}

	semicolon := Token{Type: SEMICOLON, Lexeme: ";", Line: tokens[last].Line}
	fixed := append([]Token{}, tokens[:last]...)
	return append(fixed, semicolon, tokens[last])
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

// printTree prints nothing at all for a file with no expressions
func printTree(program Program) {
	if len(program.Expressions) > 0 {
		fmt.Println(PrintAst(program))
	}
}
