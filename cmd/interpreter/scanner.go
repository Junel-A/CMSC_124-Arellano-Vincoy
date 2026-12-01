package main

// Scanner keeps track of where we are in the source code
type Scanner struct {
	source  string
	tokens  []Token
	start   int // where the current lexeme begins
	current int // the next character to read
	line    int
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
	switch s.advance() {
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
		s.addToken(SLASH)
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
	}
}

// advance returns the current character and moves forward
func (s *Scanner) advance() byte {
	c := s.source[s.current]
	s.current++
	return c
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

// addToken saves the text from start up to current as a token
func (s *Scanner) addToken(tokenType TokenType) {
	text := s.source[s.start:s.current]
	s.tokens = append(s.tokens, Token{Type: tokenType, Lexeme: text, Line: s.line})
}
