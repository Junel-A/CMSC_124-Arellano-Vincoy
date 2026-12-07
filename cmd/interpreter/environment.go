package main

// Environment holds the variables of one scope.
// enclosing points to the scope around it, or is nil for the global one.
type Environment struct {
	values    map[string]Value
	enclosing *Environment
}

// NewEnvironment makes an empty scope inside the given one
func NewEnvironment(enclosing *Environment) *Environment {
	return &Environment{values: map[string]Value{}, enclosing: enclosing}
}

// Define creates a variable in this scope only, it never looks outward
func (e *Environment) Define(name string, value Value) {
	e.values[name] = value
}

// Get finds a variable here, then outward, or fails if nobody has it
func (e *Environment) Get(name Token) (Value, error) {
	// the "ok" check matters; bakante is stored in nil, so we cannot test
	// the value itself to know whether the name exists
	if v, ok := e.values[name.Lexeme]; ok {
		return v, nil
	}
	if e.enclosing != nil {
		return e.enclosing.Get(name)
	}
	return nil, &RuntimeError{Token: name, Message: "Undefined variable '" + name.Lexeme + "'."}
}

// Assign changes an existing variable here or outward, and never creates one
func (e *Environment) Assign(name Token, value Value) error {
	if _, ok := e.values[name.Lexeme]; ok {
		e.values[name.Lexeme] = value
		return nil
	}
	if e.enclosing != nil {
		return e.enclosing.Assign(name, value)
	}
	return &RuntimeError{Token: name, Message: "Undefined variable '" + name.Lexeme + "'."}
}
