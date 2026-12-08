package main

import "testing"

// TestNativeTipo checks whether tipo() returns the correct type name for different Sakay values.
func TestNativeTipo(t *testing.T) {
	tests := []struct {
		name  string
		value Value
		want  string
	}{
		{"nil value", nil, "bakante"},
		{"boolean value", true, "boolean"},
		{"number value", 123.0, "numero"},
		{"string value", "hello", "teksto"},
	}

	native := &NativeFunction{
		name:  "tipo",
		arity: 1,
		fn: func(args []Value) Value {
			return typeName(args[0])
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := native.Call(nil, []Value{tt.value})

			if err != nil {
				t.Fatalf("Call() returned error: %v", err)
			}

			if got != tt.want {
				t.Errorf("tipo() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNativeTeksto checks whether teksto() converts different values into strings.
func TestNativeTeksto(t *testing.T) {
	tests := []struct {
		name  string
		value Value
		want  string
	}{
		{"number", 123.0, "123"},
		{"boolean", true, "huo"},
		{"nil", nil, "bakante"},
		{"string", "hello", "hello"},
	}

	native := &NativeFunction{
		name:  "teksto",
		arity: 1,
		fn: func(args []Value) Value {
			return stringify(args[0])
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := native.Call(nil, []Value{tt.value})

			if err != nil {
				t.Fatalf("Call() returned error: %v", err)
			}

			if got != tt.want {
				t.Errorf("teksto() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNativeArity checks the required argument count of each built-in native function.
func TestNativeArity(t *testing.T) {
	env := NewEnvironment(nil)
	defineNatives(env)

	tests := []struct {
		name string
		want int
	}{
		{"oras", 0},
		{"tipo", 1},
		{"teksto", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := env.Get(Token{Lexeme: tt.name})

			if err != nil {
				t.Fatalf("Could not find native function: %v", err)
			}

			native, ok := value.(Callable)
			if !ok {
				t.Fatalf("%s is not callable", tt.name)
			}

			if native.Arity() != tt.want {
				t.Errorf(
					"%s Arity() = %d, want %d",
					tt.name,
					native.Arity(),
					tt.want,
				)
			}
		})
	}
}
