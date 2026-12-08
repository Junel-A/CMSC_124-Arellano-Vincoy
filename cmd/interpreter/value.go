package main

import "strconv"

// Value is any runtime value in Sakay. It holds only one of:
// float64 (numbers), string, bool (huo and indi), or nil (bakante)
type Value any

// isTruthy decides whether a value counts as true in a condition.
// Only indi (false) and bakante (nil) are falsey.
// Everything else is truthy, including 0 and the empty string.
func isTruthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x // true stays true, false stays false
	}
	return true
}

// isEqual decides whether two values are equal.
// Two nils are equal, and one nil is never equal to anything else.
// Otherwise Go's == compares the type and the value together,
// so different types are never equal: 1 == "1" is false.
func isEqual(a, b Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a == b
}

// stringify turns a value into the text that --eval prints.
// nil prints as bakante, booleans as huo and indi, and strings print
// without quotes. Numbers drop a trailing .0, so 5.0 prints as 5.
func stringify(v Value) string {
	switch x := v.(type) {
	case nil:
		return "bakante"
	case bool:
		if x {
			return "huo"
		}
		return "indi"
	case string:
		return x
	case float64:
		// 'f' means plain decimal notation, and -1 means as few digits as needed
		return strconv.FormatFloat(x, 'f', -1, 64)
	case *UserFunction:
		return "<ruta " + x.declaration.Name.Lexeme + ">"
	case *NativeFunction:
		return "<native " + x.name + ">"
	}
	return ""
}
