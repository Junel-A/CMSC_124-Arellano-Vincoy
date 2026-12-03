package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Scanner keeps track of where we are in the source code
type Scanner struct {
	source   string
	tokens   []Token
	start    int // where the current lexeme begins
	current  int // the next character to read
	line     int
	HadError bool // true if any lexical error was found
}

// NewScanner prepares a scanner that starts at the first line
func NewScanner(source string) *Scanner {
	return &Scanner{source: source, line: 1}
}

// ScanTokens reads the whole source and returns its tokens
func (s *Scanner) ScanTokens() []Token {
	for !s.isAtEnd() {
		s.start = s.current
		s.scanToken()
	}

	// the parser will need this to know where to stop
	s.tokens = append(s.tokens, Token{Type: EOF, Line: s.line})
	return s.tokens
}

// scanToken reads a character and decides what token it is
func (s *Scanner) scanToken() {
	c := s.advance()

	switch c {
	case '(':
		s.addToken(LEFT_PAREN)
	case ')':
		s.addToken(RIGHT_PAREN)
	case '{':
		s.addToken(LEFT_BRACE)
	case '}':
		s.addToken(RIGHT_BRACE)
	case ',':
		s.addToken(COMMA)
	case '.':
		s.addToken(DOT)
	case ';':
		s.addToken(SEMICOLON)
	case '/':
		if s.match('/') {
			// a comment runs to the end of the line, we stop before the newline so it still gets counted
			for s.peek() != '\n' && !s.isAtEnd() {
				s.advance()
			}
		} else {
			s.addToken(SLASH)
		}
	case '+':
		s.addToken(PLUS)
	case '-':
		s.addToken(MINUS)
	case '*':
		s.addToken(STAR)
	case '=':
		if s.match('=') {
			s.addToken(EQUAL_EQUAL)
		} else {
			s.addToken(EQUAL)
		}
	case '!':
		if s.match('=') {
			s.addToken(BANG_EQUAL)
		} else {
			s.addToken(BANG)
		}
	case '<':
		if s.match('=') {
			s.addToken(LESS_EQUAL)
		} else {
			s.addToken(LESS)
		}
	case '>':
		if s.match('=') {
			s.addToken(GREATER_EQUAL)
		} else {
			s.addToken(GREATER)
		}
	case ' ', '\r', '\t':
		// spaces only separate tokens so we skip them
	case '\n':
		// count each new line so tokens report the right location
		s.line++
	case '"':
		s.str()
	default:
		if isDigit(c) {
			s.number()
		} else if isAlpha(c) {
			s.identifier()
		} else {
			s.reportError(s.line, fmt.Sprintf("Unexpected character '%c'.", c))
		}
	}
}

// advance returns the current character and moves forward
func (s *Scanner) advance() byte {
	c := s.source[s.current]
	s.current++
	return c
}

// number reads a whole number or a decimal
func (s *Scanner) number() {
	for isDigit(s.peek()) {
		s.advance()
	}

	// a dot belongs to the number only when a digit comes after it
	if s.peek() == '.' && isDigit(s.peekNext()) {
		s.advance()

		for isDigit(s.peek()) {
			s.advance()
		}
	}

	// the text has only digits and maybe a dot so it is safe to convert
	value, _ := strconv.ParseFloat(s.source[s.start:s.current], 64)
	s.addLiteral(NUMBER, value)
}

// peek looks at the next character without taking it
func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		return 0
	}

	return s.source[s.current]
}

// peekNext looks one character past peek
func (s *Scanner) peekNext() byte {
	if s.current+1 >= len(s.source) {
		return 0
	}

	return s.source[s.current+1]
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// match takes the next character only if it is the one we expect
func (s *Scanner) match(expected byte) bool {
	if s.isAtEnd() || s.source[s.current] != expected {
		return false
	}

	s.current++
	return true
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}

// addToken saves a token that has no literal value
func (s *Scanner) addToken(tokenType TokenType) {
	s.addLiteral(tokenType, nil)
}

// addLiteral saves the text from start up to current along with its value
func (s *Scanner) addLiteral(tokenType TokenType, literal any) {
	text := s.source[s.start:s.current]
	s.tokens = append(s.tokens, Token{Type: tokenType, Lexeme: text, Literal: literal, Line: s.line})
}

// reportError prints a diagnostic to stderr and remembers that the scan failed
func (s *Scanner) reportError(line int, message string) {
	fmt.Fprintf(os.Stderr, "[line %d] Error: %s\n", line, message)
	s.HadError = true
}

// identifier reads the whole word first, then checks if it is a keyword
func (s *Scanner) identifier() {
	for isAlpha(s.peek()) || isDigit(s.peek()) {
		s.advance()
	}

	text := s.source[s.start:s.current]
	tokenType, isKeyword := keywords[text]
	if !isKeyword {
		tokenType = IDENTIFIER
	}
	s.addToken(tokenType)
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

// str reads a string
func (s *Scanner) str() {
	// value collects the real characters of the string one by one
	var value strings.Builder

	for !s.isAtEnd() && s.peek() != '"' && s.peek() != '\n' {
		c := s.advance()

		if c != '\\' {
			value.WriteByte(c)
			continue
		}

		// a backslash starts an escape sequence
		if s.isAtEnd() || s.peek() == '\n' {
			break
		}

		// read the character after the backslash and translate it
		escaped := s.advance()
		switch escaped {
		case 'n':
			value.WriteByte('\n')
		case 't':
			value.WriteByte('\t')
		case '"':
			value.WriteByte('"')
		case '\\':
			value.WriteByte('\\')
		default:
			s.reportError(s.line, fmt.Sprintf("Invalid escape sequence '\\%c'.", escaped))
		}
	}

	// no closing quote found so the string is unterminated and makes no token
	if s.isAtEnd() || s.peek() == '\n' {
		s.reportError(s.line, "Unterminated string.")
		return
	}

	s.advance()
	s.addLiteral(STRING, value.String())
}
