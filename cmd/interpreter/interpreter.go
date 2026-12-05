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
	switch e := expr.(type) {
	case Literal:
		return e.Value, nil
	case Grouping:
		return in.Evaluate(e.Expression)
	case Unary:
		return in.evalUnary(e)
	}
	return nil, nil
}

// evalUnary handles - and !
func (in *Interpreter) evalUnary(e Unary) (Value, error) {
	right, err := in.Evaluate(e.Right)
	if err != nil {
		return nil, err
	}

	if e.Operator.Type == MINUS {
		number, ok := right.(float64)
		if !ok {
			return nil, &RuntimeError{e.Operator, "Operand must be a number."}
		}
		return -number, nil
	}

	// the only other unary operator is !
	return !isTruthy(right), nil
}
