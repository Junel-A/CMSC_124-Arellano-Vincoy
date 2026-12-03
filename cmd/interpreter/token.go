package main

import (
	"fmt"
	"strconv"
)

// TokenType is the category of a token
type TokenType string

// every kind of token our scanner can make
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
	NUMBER        TokenType = "NUMBER"
	IDENTIFIER    TokenType = "IDENTIFIER"
	STRING        TokenType = "STRING"
	VAR           TokenType = "VAR"
	PRINT         TokenType = "PRINT"
	IF            TokenType = "IF"
	ELSE          TokenType = "ELSE"
	WHILE         TokenType = "WHILE"
	TRUE          TokenType = "TRUE"
	FALSE         TokenType = "FALSE"
	NIL           TokenType = "NIL"
	FOR           TokenType = "FOR"
	FUN           TokenType = "FUN"
	RETURN        TokenType = "RETURN"
	AND           TokenType = "AND"
	OR            TokenType = "OR"
	EOF           TokenType = "EOF"
)

// reserved words
var keywords = map[string]TokenType{
	"karga":   VAR,
	"singgit": PRINT,
	"kon":     IF,
	"kundi":   ELSE,
	"libot":   WHILE,
	"biyahe":  FOR,
	"ruta":    FUN,
	"lugar":   RETURN,
	"huo":     TRUE,
	"indi":    FALSE,
	"bakante": NIL,
	"kag":     AND,
	"ukon":    OR,
}

// Token holds the details of one piece of source code
type Token struct {
	Type    TokenType
	Lexeme  string
	Literal any
	Line    int
}

// String controls how a token looks when printed
func (t Token) String() string {
	literal := "null"

	switch value := t.Literal.(type) {
	case float64:
		// print the plain number so large values stay readable
		literal = strconv.FormatFloat(value, 'f', -1, 64)
	case string:
		// show escapes as text so every token stays on one printed line
		quoted := strconv.Quote(value)
		literal = quoted[1 : len(quoted)-1]
	}

	return fmt.Sprintf("Token(type=%s, lexeme=%s, literal=%s, line=%d)",
		t.Type, t.Lexeme, literal, t.Line)
}
