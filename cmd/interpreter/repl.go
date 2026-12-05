package main

import (
	"bufio"
	"fmt"
	"os"
)

// runRepl reads one line at a time and prints its value.
func runRepl() {
	reader := bufio.NewScanner(os.Stdin)

	// one interpreter for the whole session
	interpreter := NewInterpreter()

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

		for _, expr := range program.Expressions {
			value, err := interpreter.Evaluate(expr)

			// a runtime error only skips this line, the session goes on
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				break
			}
			fmt.Println(stringify(value))
		}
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
