package main

import "testing"

// TestPrintAstVariable checks that a variable expression prints its name.
func TestPrintAstVariable(t *testing.T) {
	expr := Variable{
		Name: Token{Lexeme: "x"},
	}

	got := PrintAst(expr)
	want := "x"

	if got != want {
		t.Errorf("PrintAst() = %q, want %q", got, want)
	}
}

// TestPrintAstAssign checks that an assignment prints its name and value.
func TestPrintAstAssign(t *testing.T) {
	expr := Assign{
		Name:  Token{Lexeme: "x"},
		Value: Literal{Value: 10.0},
	}

	got := PrintAst(expr)
	want := "(= x 10.0)"

	if got != want {
		t.Errorf("PrintAst() = %q, want %q", got, want)
	}
}

// TestPrintAstAssignBinary checks that an assignment can contain a binary expression.
func TestPrintAstAssignBinary(t *testing.T) {
	expr := Assign{
		Name: Token{Lexeme: "x"},
		Value: Binary{
			Left:     Literal{Value: 1.0},
			Operator: Token{Lexeme: "+"},
			Right:    Literal{Value: 2.0},
		},
	}

	got := PrintAst(expr)
	want := "(= x (+ 1.0 2.0))"

	if got != want {
		t.Errorf("PrintAst() = %q, want %q", got, want)
	}
}

// TestPrintAstCallNoArguments checks that a function call without arguments prints only the function name
func TestPrintAstCallNoArguments(t *testing.T) {
	expr := Call{
		Callee: Variable{
			Name: Token{Lexeme: "greet"},
		},
		Arguments: []Expr{}, // no arguments needed
	}

	got := PrintAst(expr)  // get the printed AST
	want := "(call greet)" // expected output

	if got != want {
		t.Errorf("PrintAst() = %q, want %q", got, want)
	}
}

// TestPrintAstCallWithArguments checks that a function call prints the function name followed by its arguments.
func TestPrintAstCallWithArguments(t *testing.T) {
	expr := Call{
		Callee: Variable{
			Name: Token{Lexeme: "add"},
		},
		Arguments: []Expr{
			Literal{Value: 1.0}, // first argument
			Literal{Value: 2.0}, // second argument.
		},
	}

	got := PrintAst(expr)        // get the printed AST
	want := "(call add 1.0 2.0)" // expected output

	if got != want {
		t.Errorf("PrintAst() = %q, want %q", got, want)
	}
}
