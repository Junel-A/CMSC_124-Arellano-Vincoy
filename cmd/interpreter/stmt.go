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

// these empty methods mark each type as a Stmt
func (ExprStmt) stmtNode()  {}
func (PrintStmt) stmtNode() {}
func (VarStmt) stmtNode()   {}
func (BlockStmt) stmtNode() {}
