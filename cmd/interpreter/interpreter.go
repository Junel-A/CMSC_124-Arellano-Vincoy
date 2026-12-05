package main

// Interpreter walks the tree and works out the value of each expression
type Interpreter struct{}

// NewInterpreter makes an interpreter ready to use
func NewInterpreter() *Interpreter {
	return &Interpreter{}
}

// Evaluate works out the value of one expression.
// A runtime problem comes back as an error instead of a value.
func (in *Interpreter) Evaluate(expr Expr) (Value, error) {
	// still a stub, the real work comes in the next commits
	return nil, nil
}
