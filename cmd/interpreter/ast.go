package main

// Expr is any piece of code that produces a value.
// Every node type below is an Expr.
type Expr interface {
	exprNode()
}

// Program is the root of the tree: every expression in the file sits under it
type Program struct {
	Expressions []Expr
}

// Literal is a plain value written in the code, like 3.5 or "sakay"
type Literal struct {
	Value any // float64, string, bool, or nil for bakante
}

// Unary has one operand, like -5 or !huo
type Unary struct {
	Operator Token
	Right    Expr
}

// Binary has two operands, like 1 + 2 or a kag b
type Binary struct {
	Left     Expr
	Operator Token
	Right    Expr
}

// Grouping is an expression wrapped in parentheses
type Grouping struct {
	Expression Expr
}

// Variable reads the value stored under a name, like x
type Variable struct {
	Name Token
}

// Assign changes the value of an existing variable, like x = 5
type Assign struct {
	Name  Token
	Value Expr
}

// Call applies a function to arguments, like add(1, 2)
// Paren is the closing bracket, kept so errors can point at the right line
type Call struct {
	Callee    Expr
	Paren     Token
	Arguments []Expr
}

func (Call) exprNode() {}

func (Variable) exprNode() {}
func (Assign) exprNode()   {}

// these empty methods mark each type as an Expr
func (Program) exprNode()  {}
func (Literal) exprNode()  {}
func (Unary) exprNode()    {}
func (Binary) exprNode()   {}
func (Grouping) exprNode() {}
