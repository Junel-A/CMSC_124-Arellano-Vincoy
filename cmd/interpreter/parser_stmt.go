package main

// ParseProgram reads the whole file as a list of statements.
// Parse, which only reads expressions, stays for the --parse and --eval flags.
func (p *Parser) ParseProgram() []Stmt {
	var statements []Stmt

	for !p.atEnd() {
		stmt, ok := p.declaration()
		if ok {
			statements = append(statements, stmt)
		}
	}

	return statements
}

// declaration parses one declaration or statement.
// If the code is wrong it reports the problem, skips ahead, and
// returns false so the caller can carry on with the next one.
func (p *Parser) declaration() (stmt Stmt, ok bool) {
	start := p.current
	defer func() {
		if r := recover(); r != nil {
			// only catch our own parse errors, let real bugs crash loudly
			if _, isParseError := r.(parseError); !isParseError {
				panic(r)
			}
			p.synchronizeStatement(start)
			ok = false
		}
	}()

	if p.match(VAR) {
		return p.varDeclaration(), true
	}
	return p.statement(), true
}

// varDeclaration parses karga name; or karga name = value;
func (p *Parser) varDeclaration() Stmt {
	name := p.consume(IDENTIFIER, "Expect variable name.")

	var initializer Expr
	if p.match(EQUAL) {
		initializer = p.expression()
	}

	p.consume(SEMICOLON, "Expect ';' after variable declaration.")
	return VarStmt{Name: name, Initializer: initializer}
}

// statement picks which kind of statement comes next
func (p *Parser) statement() Stmt {
	if p.match(PRINT) {
		return p.printStatement()
	}
	if p.match(LEFT_BRACE) {
		return BlockStmt{Statements: p.block()}
	}
	return p.exprStatement()
}

// printStatement parses singgit value;
func (p *Parser) printStatement() Stmt {
	value := p.expression()
	p.consume(SEMICOLON, "Expect ';' after value.")
	return PrintStmt{Expression: value}
}

// exprStatement parses an expression used as a statement
func (p *Parser) exprStatement() Stmt {
	expr := p.expression()
	p.consume(SEMICOLON, "Expect ';' after expression.")
	return ExprStmt{Expression: expr}
}

// block parses statements up to the closing brace.
// The opening brace is already used by the caller.
func (p *Parser) block() []Stmt {
	var statements []Stmt

	for !p.check(RIGHT_BRACE) && !p.atEnd() {
		stmt, ok := p.declaration()
		if ok {
			statements = append(statements, stmt)
		}
	}

	p.consume(RIGHT_BRACE, "Expect '}' after block.")
	return statements
}

// synchronizeStatement skips tokens after a mistake until a new statement
// can plausibly begin: just after a semicolon, or just before a keyword
// that starts a statement or a brace. start is where the broken statement
// began. If nothing was used since then, one token is skipped so this
// can never loop forever.
func (p *Parser) synchronizeStatement(start int) {
	if p.current == start && !p.atEnd() {
		p.advance()
	}

	for !p.atEnd() {
		if p.previous().Type == SEMICOLON {
			return
		}

		switch p.peek().Type {
		case VAR, PRINT, LEFT_BRACE, RIGHT_BRACE:
			return
		}
		p.advance()
	}
}
