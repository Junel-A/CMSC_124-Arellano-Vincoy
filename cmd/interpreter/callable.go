package main

// Callable is anything that can be called like f(1, 2).
// User functions and native functions both fit this shape.
type Callable interface {
	Arity() int
	Call(in *Interpreter, args []Value) (Value, error)
}

// ReturnSignal carries the value of a lugar statement up to the call waiting for it.
// It is not a real error. It just travels up the same way errors do.
type ReturnSignal struct {
	Value Value
}

// Error is only here so ReturnSignal can travel through functions that return error
func (r *ReturnSignal) Error() string {
	return "return signal"
}
