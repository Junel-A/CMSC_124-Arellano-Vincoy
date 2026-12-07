package main

import (
	"fmt"
	"os"
)

// Parser walks through the tokens from the scanner
type Parser struct {
	tokens        []Token
	current       int  // the next token we have not used yet
	HadError      bool // true if any syntax error was found
	functionDepth int  // how many ruta bodies we are inside, so lugar can be checked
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

// expression is the top rule, it starts at the loosest operator
func (p *Parser) expression() Expr {
	return p.assignment()
}

// assignment handles x = value. It is right associative, so a = b = 4 works.
// The left side is parsed as a normal expression first and checked afterward.
func (p *Parser) assignment() Expr {
	expr := p.or()

	if p.match(EQUAL) {
		equals := p.previous()
		value := p.assignment()

		if variable, ok := expr.(Variable); ok {
			return Assign{Name: variable.Name, Value: value}
		}

		// the parser is not lost, only the target is wrong, so no need to panic
		p.reportError(equals, "Invalid assignment target.")
	}

	return expr
}

// Expression grammar (from lowest to highest precedence):
// expression -> assignment
// assignment -> IDENTIFIER "=" assignment | or
// or 		  -> and ("ukon" and )*
// and 		  -> equality ("kag" equality )*
// equality   -> comparison ( ( "!=" | "==" ) comparison )*
// comparison -> term ( ( ">" | ">=" | "<" | "<=" ) term )*
// term	      -> factor ( ( "-" | "+" ) factor )*
// factor     -> unary ( ( "/" | "*" ) unary )*
// unary      -> ( "!" | "-" ) unary | primary
// primary    -> "huo" | "indi" | "bakante" | NUMBER | STRING | IDENTIFIER | "(" expression ")"
// Binary operators at the same precedence level are left-associative.
// Unary operators can be chained.

// or handles ukon, the loosest binary operator
func (p *Parser) or() Expr {
	expr := p.and()
	for p.match(OR) {
		operator := p.previous()
		right := p.and()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// and handles kag, which binds tighter than ukon
func (p *Parser) and() Expr {
	expr := p.equality()
	for p.match(AND) {
		operator := p.previous()
		right := p.equality()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// equality handles == and !=
func (p *Parser) equality() Expr {
	expr := p.comparison()
	for p.match(BANG_EQUAL, EQUAL_EQUAL) {
		operator := p.previous()
		right := p.comparison()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// comparison handles >, >=, < and <=
func (p *Parser) comparison() Expr {
	expr := p.term()
	for p.match(GREATER, GREATER_EQUAL, LESS, LESS_EQUAL) {
		operator := p.previous()
		right := p.term()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// term handles + and -
func (p *Parser) term() Expr {
	expr := p.factor()
	for p.match(MINUS, PLUS) {
		operator := p.previous()
		right := p.factor()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// factor handles * and /
func (p *Parser) factor() Expr {
	expr := p.unary()
	for p.match(SLASH, STAR) {
		operator := p.previous()
		right := p.unary()
		expr = Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

// unary handles ! and -, and calls itself so they can be chained
func (p *Parser) unary() Expr {
	if p.match(BANG, MINUS) {
		operator := p.previous()
		right := p.unary()
		return Unary{Operator: operator, Right: right}
	}
	return p.call()
}

// call is a primary followed by any number of ( arguments ).
// Calling works on any expression, so f(1)(2) is a call on a call.
func (p *Parser) call() Expr {
	expr := p.primary()

	for p.match(LEFT_PAREN) {
		expr = p.finishCall(expr)
	}

	return expr
}

// finishCall reads the arguments and the closing bracket.
// The opening bracket is already used by the caller.
func (p *Parser) finishCall(callee Expr) Expr {
	var arguments []Expr

	if !p.check(RIGHT_PAREN) {
		for {
			arguments = append(arguments, p.expression())
			if !p.match(COMMA) {
				break
			}
		}
	}

	paren := p.consume(RIGHT_PAREN, "Expect ')' after arguments.")
	return Call{Callee: callee, Paren: paren, Arguments: arguments}
}

// primary is the tightest level: values and parentheses
func (p *Parser) primary() Expr {
	if p.match(FALSE) {
		return Literal{Value: false}
	}
	if p.match(TRUE) {
		return Literal{Value: true}
	}
	if p.match(NIL) {
		return Literal{Value: nil}
	}
	if p.match(NUMBER, STRING) {
		return Literal{Value: p.previous().Literal}
	}
	if p.match(IDENTIFIER) {
		return Variable{Name: p.previous()}
	}
	if p.match(LEFT_PAREN) {
		expr := p.expression()
		p.consume(RIGHT_PAREN, "Expect ')' after expression.")
		return Grouping{Expression: expr}
	}

	p.reportError(p.peek(), "Expect expression.")
	panic(parseError{})
}

// Parse reads the whole file and returns one Program tree.
// Every expression must end with a semicolon.
func (p *Parser) Parse() Program {
	var expressions []Expr

	for !p.atEnd() {
		expr, ok := p.expressionStatement()
		if ok {
			expressions = append(expressions, expr)
		}
	}

	return Program{Expressions: expressions}
}

// expressionStatement parses one expression and its semicolon.
// If the code is wrong it reports the problem, skips ahead, and
// returns false so the caller can carry on with the next expression.
func (p *Parser) expressionStatement() (expr Expr, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			// only catch our own parse errors, let real bugs crash loudly
			if _, isParseError := r.(parseError); !isParseError {
				panic(r)
			}
			p.synchronize()
			ok = false
		}
	}()

	expr = p.expression()
	p.consume(SEMICOLON, "Expect ';' after expression.")
	return expr, true
}

// synchronize skips tokens until just after the next semicolon,
// so one mistake does not hide the errors that come after it.
// It always uses at least one token, so it can never loop forever.
func (p *Parser) synchronize() {
	for !p.atEnd() {
		if p.advance().Type == SEMICOLON {
			return
		}
	}
}
