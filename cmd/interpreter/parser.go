package main

import (
	"fmt"
	"os"
)

// Parser walks through the tokens from the scanner
type Parser struct {
	tokens   []Token
	current  int  // the next token we have not used yet
	HadError bool // true if any syntax error was found
}

// parseError is thrown with panic and caught in the parser,
// so one mistake does not stop the whole run
type parseError struct{}

// NewParser prepares a parser at the first token
func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

// peek looks at the current token without using it
func (p *Parser) peek() Token {
	return p.tokens[p.current]
}

// previous returns the token we just used
func (p *Parser) previous() Token {
	return p.tokens[p.current-1]
}

// atEnd is true when only the EOF token is left
func (p *Parser) atEnd() bool {
	return p.peek().Type == EOF
}

// advance uses the current token and returns it
func (p *Parser) advance() Token {
	if !p.atEnd() {
		p.current++
	}
	return p.previous()
}

// check tells if the current token has this type, without using it
func (p *Parser) check(t TokenType) bool {
	if p.atEnd() {
		return false
	}
	return p.peek().Type == t
}

// match uses the current token if it is one of the given types
func (p *Parser) match(types ...TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			p.advance()
			return true
		}
	}
	return false
}

// consume expects a certain token, and gives up on this
// expression with an error message if it is not there
func (p *Parser) consume(t TokenType, message string) Token {
	if p.check(t) {
		return p.advance()
	}
	p.reportError(p.peek(), message)
	panic(parseError{})
}

// reportError prints the problem to stderr and remembers it happened
func (p *Parser) reportError(token Token, message string) {
	p.HadError = true
	if token.Type == EOF {
		fmt.Fprintf(os.Stderr, "[line %d] Error at end: %s\n", token.Line, message)
		return
	}
	fmt.Fprintf(os.Stderr, "[line %d] Error at '%s': %s\n", token.Line, token.Lexeme, message)
}
