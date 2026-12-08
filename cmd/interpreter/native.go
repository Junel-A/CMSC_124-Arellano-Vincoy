package main

import "time"

// NativeFunction is a function written in Go instead of Sakay
type NativeFunction struct {
	name  string
	arity int
	fn    func(args []Value) Value
}

func (n *NativeFunction) Arity() int { return n.arity }

func (n *NativeFunction) Call(in *Interpreter, args []Value) (Value, error) {
	return n.fn(args), nil
}

// defineNatives puts the built-ins in the global environment
// before any user code runs
func defineNatives(env *Environment) {
	env.Define("oras", &NativeFunction{"oras", 0, func(args []Value) Value {

		return float64(time.Now().UnixNano()) / 1e9
	}})
	env.Define("tipo", &NativeFunction{"tipo", 1, func(args []Value) Value {
		return typeName(args[0])
	}})
	env.Define("teksto", &NativeFunction{"teksto", 1, func(args []Value) Value {
		return stringify(args[0])
	}})
}

// typeName gives the name of a value's type as a string
func typeName(v Value) string {
	switch v.(type) {
	case nil:
		return "bakante"
	case bool:
		return "boolean"
	case float64:
		return "numero"
	case string:
		return "teksto"
	case Callable:
		return "ruta"
	}
	return "unknown"
}
