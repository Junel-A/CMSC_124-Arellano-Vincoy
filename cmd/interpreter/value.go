package main

// Value is whatever an expression turns into when it runs.
// It is a float64, a string, a bool, or nil for bakante.
type Value any

// isTruthy decides if a value counts as true in kag, ukon and !
func isTruthy(v Value) bool {
	// still a stub, the real rule comes in the next commit
	return false
}

// isEqual tells if two values are equal, whatever their types
func isEqual(a, b Value) bool {
	// still a stub, the real rule comes in the next commit
	return false
}

// stringify turns a value into the text that gets printed
func stringify(v Value) string {
	// still a stub, the real rule comes in the next commit
	return ""
}
