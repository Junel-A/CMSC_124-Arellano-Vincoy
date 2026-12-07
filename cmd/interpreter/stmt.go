package main

// Stmt is any piece of code that does something instead of giving back a value.
// Every statement type below is a Stmt.
type Stmt interface {
	stmtNode()
}

// ExprStmt is an expression used as a statement, like 1 + 2;
type ExprStmt struct {
	Expression Expr
}

// PrintStmt shows the value of an expression, like singgit x;
type PrintStmt struct {
	Expression Expr
}

// VarStmt creates a variable, like karga x = 1; (Initializer is nil for karga x;)
type VarStmt struct {
	Name        Token
	Initializer Expr
}

// BlockStmt is a list of statements inside braces, with its own scope
type BlockStmt struct {
	Statements []Stmt
}

// IfStmt picks a branch, like kon (x > 1) singgit x; kundi singgit 0;
// Else is nil when there is no kundi
type IfStmt struct {
	Condition Expr
	Then      Stmt
	Else      Stmt
}

// WhileStmt repeats its body while the condition is truthy, like libot (x < 3) { ... }
type WhileStmt struct {
	Condition Expr
	Body      Stmt
}

// FunStmt declares a function, like ruta add(a, b) { lugar a + b; }
type FunStmt struct {
	Name   Token
	Params []Token
	Body   []Stmt
}

// ReturnStmt leaves a function with a value, like lugar 5; (Value is nil for lugar;)
type ReturnStmt struct {
	Keyword Token
	Value   Expr
}

func (IfStmt) stmtNode()     {}
func (WhileStmt) stmtNode()  {}
func (FunStmt) stmtNode()    {}
func (ReturnStmt) stmtNode() {}

// these empty methods mark each type as a Stmt
func (ExprStmt) stmtNode()  {}
func (PrintStmt) stmtNode() {}
func (VarStmt) stmtNode()   {}
func (BlockStmt) stmtNode() {}
