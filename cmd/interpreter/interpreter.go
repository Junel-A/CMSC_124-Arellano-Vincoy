package main

import "fmt"

// Interpreter walks the tree and works out the value of each expression.
// env is the scope that is active right now.
type Interpreter struct {
	env *Environment
}

// NewInterpreter makes an interpreter with an empty global scope
func NewInterpreter() *Interpreter {
	return &Interpreter{env: NewEnvironment(nil)}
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
	case Binary:
		return in.evalBinary(e)
	case Variable:
		return in.env.Get(e.Name)
	case Assign:
		return in.evalAssign(e)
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

// evalBinary handles every operator that has a left and a right side
func (in *Interpreter) evalBinary(e Binary) (Value, error) {
	// kag and ukon may skip the right side, so they are handled first
	if e.Operator.Type == AND || e.Operator.Type == OR {
		left, err := in.Evaluate(e.Left)
		if err != nil {
			return nil, err
		}
		if e.Operator.Type == OR && isTruthy(left) {
			return left, nil
		}
		if e.Operator.Type == AND && !isTruthy(left) {
			return left, nil
		}
		return in.Evaluate(e.Right)
	}

	// the left side always runs first
	left, err := in.Evaluate(e.Left)
	if err != nil {
		return nil, err
	}
	right, err := in.Evaluate(e.Right)
	if err != nil {
		return nil, err
	}

	switch e.Operator.Type {
	case EQUAL_EQUAL:
		return isEqual(left, right), nil
	case BANG_EQUAL:
		return !isEqual(left, right), nil
	case PLUS:
		return add(e.Operator, left, right)
	}

	// everything left needs two numbers
	a, ok1 := left.(float64)
	b, ok2 := right.(float64)
	if !ok1 || !ok2 {
		return nil, &RuntimeError{e.Operator, "Operands must be numbers."}
	}

	switch e.Operator.Type {
	case MINUS:
		return a - b, nil
	case STAR:
		return a * b, nil
	case SLASH:
		if b == 0 {
			return nil, &RuntimeError{e.Operator, "Division by zero."}
		}
		return a / b, nil
	case GREATER:
		return a > b, nil
	case GREATER_EQUAL:
		return a >= b, nil
	case LESS:
		return a < b, nil
	case LESS_EQUAL:
		return a <= b, nil
	}
	return nil, nil
}

// add joins two strings or adds two numbers, and nothing else
func add(op Token, left, right Value) (Value, error) {
	if a, ok := left.(float64); ok {
		if b, ok := right.(float64); ok {
			return a + b, nil
		}
	}
	if a, ok := left.(string); ok {
		if b, ok := right.(string); ok {
			return a + b, nil
		}
	}
	return nil, &RuntimeError{op, "Operands must be two numbers or two strings."}
}

// evalAssign works out the new value, stores it, and gives it back
func (in *Interpreter) evalAssign(e Assign) (Value, error) {
	value, err := in.Evaluate(e.Value)
	if err != nil {
		return nil, err
	}
	if err := in.env.Assign(e.Name, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Execute runs one statement. A runtime problem comes back as an error.
func (in *Interpreter) Execute(stmt Stmt) error {
	switch s := stmt.(type) {
	case ExprStmt:
		// the value is thrown away, the statement is only run for its effects
		_, err := in.Evaluate(s.Expression)
		return err
	case PrintStmt:
		value, err := in.Evaluate(s.Expression)
		if err != nil {
			return err
		}
		fmt.Println(stringify(value))
	case VarStmt:
		// a variable with no initializer holds bakante
		var value Value
		if s.Initializer != nil {
			initial, err := in.Evaluate(s.Initializer)
			if err != nil {
				return err
			}
			value = initial
		}
		in.env.Define(s.Name.Lexeme, value)
	case BlockStmt:
		return in.executeBlock(s.Statements, NewEnvironment(in.env))
	case IfStmt:
		condition, err := in.Evaluate(s.Condition)
		if err != nil {
			return err
		}
		// only the branch that is chosen is run, the other one is never touched
		if isTruthy(condition) {
			return in.Execute(s.Then)
		} else if s.Else != nil {
			return in.Execute(s.Else)
		}
	case WhileStmt:
		for {
			condition, err := in.Evaluate(s.Condition)
			if err != nil {
				return err
			}
			if !isTruthy(condition) {
				break
			}
			// an error here (or later a lugar) leaves the loop right away
			if err := in.Execute(s.Body); err != nil {
				return err
			}
		}
	}
	return nil
}

// executeBlock runs statements inside a new scope and then goes back to the old one
func (in *Interpreter) executeBlock(statements []Stmt, env *Environment) error {
	previous := in.env

	// the old scope comes back however this function ends, even after an error
	defer func() { in.env = previous }()

	in.env = env
	for _, stmt := range statements {
		if err := in.Execute(stmt); err != nil {
			return err
		}
	}
	return nil
}
