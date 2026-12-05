package main

import "fmt"

// RuntimeError is a problem found while the program is running.
// It remembers the token so the message can point at a line.
type RuntimeError struct {
	Token   Token
	Message string
}

// Error gives the message in the format the lab asks for
func (e *RuntimeError) Error() string {
	return fmt.Sprintf("[line %d] Runtime error: %s", e.Token.Line, e.Message)
}
