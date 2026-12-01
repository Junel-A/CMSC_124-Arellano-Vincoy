package main

import "fmt"

// TokenType is the category of a token
type TokenType string

const (
	LEFT_PAREN    TokenType = "LEFT_PAREN"
	RIGHT_PAREN   TokenType = "RIGHT_PAREN"
	LEFT_BRACE    TokenType = "LEFT_BRACE"
	RIGHT_BRACE   TokenType = "RIGHT_BRACE"
	COMMA         TokenType = "COMMA"
	DOT           TokenType = "DOT"
	SEMICOLON     TokenType = "SEMICOLON"
	PLUS          TokenType = "PLUS"
	MINUS         TokenType = "MINUS"
	STAR          TokenType = "STAR"
	SLASH         TokenType = "SLASH"
	EQUAL         TokenType = "EQUAL"
	EQUAL_EQUAL   TokenType = "EQUAL_EQUAL"
	BANG          TokenType = "BANG"
	BANG_EQUAL    TokenType = "BANG_EQUAL"
	LESS          TokenType = "LESS"
	LESS_EQUAL    TokenType = "LESS_EQUAL"
	GREATER       TokenType = "GREATER"
	GREATER_EQUAL TokenType = "GREATER_EQUAL"
	EOF           TokenType = "EOF"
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
