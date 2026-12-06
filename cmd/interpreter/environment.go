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
	// still a stub, the real work comes in the next commit
}

// Get finds a variable here, then outward, or fails if nobody has it
func (e *Environment) Get(name Token) (Value, error) {
	// still a stub, the real work comes in the next commit
	return nil, nil
}

// Assign changes an existing variable here or outward, and never creates one
func (e *Environment) Assign(name Token, value Value) error {
	// still a stub, the real work comes in the next commit
	return nil
}
