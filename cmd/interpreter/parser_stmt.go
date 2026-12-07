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

	if p.match(FUN) {
		return p.funDeclaration(), true
	}
	if p.match(VAR) {
		return p.varDeclaration(), true
	}
	return p.statement(), true
}

// funDeclaration parses ruta name(a, b) { body }
func (p *Parser) funDeclaration() Stmt {
	name := p.consume(IDENTIFIER, "Expect function name.")
	p.consume(LEFT_PAREN, "Expect '(' after function name.")

	var params []Token
	if !p.check(RIGHT_PAREN) {
		for {
			params = append(params, p.consume(IDENTIFIER, "Expect parameter name."))
			if !p.match(COMMA) {
				break
			}
		}
	}
	p.consume(RIGHT_PAREN, "Expect ')' after parameters.")
	p.consume(LEFT_BRACE, "Expect '{' before function body.")

	// count that we are inside a function, so lugar is allowed in the body
	p.functionDepth++
	defer func() { p.functionDepth-- }()

	body := p.block()
	return FunStmt{Name: name, Params: params, Body: body}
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
	if p.match(RETURN) {
		return p.returnStatement()
	}
	if p.match(IF) {
		return p.ifStatement()
	}
	if p.match(WHILE) {
		return p.whileStatement()
	}
	if p.match(FOR) {
		return p.forStatement()
	}
	if p.match(PRINT) {
		return p.printStatement()
	}
	if p.match(LEFT_BRACE) {
		return BlockStmt{Statements: p.block()}
	}
	return p.exprStatement()
}

// ifStatement parses kon (condition) statement, with an optional kundi statement.
// kundi is matched right after the first branch, so it always belongs to the
// nearest kon. That is how the dangling else question gets answered.
func (p *Parser) ifStatement() Stmt {
	p.consume(LEFT_PAREN, "Expect '(' after 'kon'.")
	condition := p.expression()
	p.consume(RIGHT_PAREN, "Expect ')' after condition.")

	thenBranch := p.statement()

	var elseBranch Stmt
	if p.match(ELSE) {
		elseBranch = p.statement()
	}

	return IfStmt{Condition: condition, Then: thenBranch, Else: elseBranch}
}

// whileStatement parses libot (condition) statement
func (p *Parser) whileStatement() Stmt {
	p.consume(LEFT_PAREN, "Expect '(' after 'libot'.")
	condition := p.expression()
	p.consume(RIGHT_PAREN, "Expect ')' after condition.")

	body := p.statement()
	return WhileStmt{Condition: condition, Body: body}
}

// forStatement parses biyahe (start; condition; step) statement.
// There is no for node. It is built from the nodes we already have:
//
//	{ start; libot (condition) { body; step; } }
//
// The outer block keeps the loop variable from leaking out of the loop.
func (p *Parser) forStatement() Stmt {
	p.consume(LEFT_PAREN, "Expect '(' after 'biyahe'.")

	// start part: nothing, a karga, or an expression
	var initializer Stmt
	if p.match(SEMICOLON) {
		initializer = nil
	} else if p.match(VAR) {
		initializer = p.varDeclaration()
	} else {
		initializer = p.exprStatement()
	}

	// condition part: nothing means loop forever
	var condition Expr
	if !p.check(SEMICOLON) {
		condition = p.expression()
	}
	p.consume(SEMICOLON, "Expect ';' after loop condition.")

	// step part: runs after the body each time
	var increment Expr
	if !p.check(RIGHT_PAREN) {
		increment = p.expression()
	}
	p.consume(RIGHT_PAREN, "Expect ')' after for clauses.")

	body := p.statement()

	// build it from the inside out
	if increment != nil {
		body = BlockStmt{Statements: []Stmt{body, ExprStmt{Expression: increment}}}
	}
	if condition == nil {
		condition = Literal{Value: true}
	}
	body = WhileStmt{Condition: condition, Body: body}
	if initializer != nil {
		body = BlockStmt{Statements: []Stmt{initializer, body}}
	}

	return body
}

// returnStatement parses lugar value; or lugar;
// A lugar outside any function is a syntax error.
func (p *Parser) returnStatement() Stmt {
	keyword := p.previous()
	if p.functionDepth == 0 {
		p.reportError(keyword, "Can't return from top-level code.")
	}

	var value Expr
	if !p.check(SEMICOLON) {
		value = p.expression()
	}

	p.consume(SEMICOLON, "Expect ';' after return value.")
	return ReturnStmt{Keyword: keyword, Value: value}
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
		case VAR, PRINT, IF, WHILE, FOR, FUN, RETURN, LEFT_BRACE, RIGHT_BRACE:
			return
		}
		p.advance()
	}
}
