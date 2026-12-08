package main

import "errors"

// UserFunction is a function written in Sakay with ruta.
type UserFunction struct {
	declaration FunStmt
	closure     *Environment
}

// Arity is the number of parameters the function declares
func (f *UserFunction) Arity() int {
	return len(f.declaration.Params)
}

// Call executes the function
func (f *UserFunction) Call(in *Interpreter, args []Value) (Value, error) {
	// Creates a fresh environment connected to the closure
	env := NewEnvironment(f.closure)

	// Bind arguments to their corresponding parameters
	for i, param := range f.declaration.Params {
		env.Define(param.Lexeme, args[i])
	}

	// Execute the function body
	err := in.executeBlock(f.declaration.Body, env)
	if err != nil {
		var ret *ReturnSignal

		if errors.As(err, &ret) {
			return ret.Value, nil
		}

		// Let real runtime errors continue upward
		return nil, err
	}
	// No explicit return means bakante
	return nil, nil
}
