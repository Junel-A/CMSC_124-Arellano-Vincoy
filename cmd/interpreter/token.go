package main

import "fmt"

// TokenType is the category of a token
type TokenType string

// every kind of token our scanner can make
const (
	LEFT_PAREN  TokenType = "LEFT_PAREN"
	RIGHT_PAREN TokenType = "RIGHT_PAREN"
	PLUS        TokenType = "PLUS"
	MINUS       TokenType = "MINUS"
	STAR        TokenType = "STAR"
	EOF         TokenType = "EOF"
)

// Token holds the details of one piece of source code
type Token struct {
	Type    TokenType
	Lexeme  string
	Literal any
	Line    int
}

// String controls how a token looks when printed
func (t Token) String() string {
	literal := t.Literal
	if literal == nil {
		literal = "null"
	}

	return fmt.Sprintf("Token(type=%s, lexeme=%s, literal=%v, line=%d)",
		t.Type, t.Lexeme, literal, t.Line)
}
