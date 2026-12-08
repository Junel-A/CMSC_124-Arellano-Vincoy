package main

import (
	"strconv"
	"strings"
)

// PrintAst turns a tree into text, with the operator first.
// For example 1 + 2 * 3 becomes (+ 1.0 (* 2.0 3.0))
func PrintAst(expr Expr) string {
	switch node := expr.(type) {
	case Program:
		// one expression per line
		lines := make([]string, 0, len(node.Expressions))
		for _, e := range node.Expressions {
			lines = append(lines, PrintAst(e))
		}
		return strings.Join(lines, "\n")
	case Literal:
		return formatLiteral(node.Value)
	case Unary:
		return parenthesize(node.Operator.Lexeme, node.Right)
	case Binary:
		return parenthesize(node.Operator.Lexeme, node.Left, node.Right)
	case Grouping:
		return parenthesize("group", node.Expression)
	case Variable:
		return node.Name.Lexeme
	case Assign:
		return "(= " + node.Name.Lexeme + " " + PrintAst(node.Value) + ")"
	case Call:
		children := append([]Expr{node.Callee}, node.Arguments...) // put the function being called first, followed by its arguments
		return parenthesize("call", children...)                   // print the call using the "call" label
	}
	return ""
}

// parenthesize wraps a name and its children in one pair of brackets
func parenthesize(name string, children ...Expr) string {
	var b strings.Builder
	b.WriteString("(" + name)
	for _, child := range children {
		b.WriteString(" " + PrintAst(child))
	}
	b.WriteString(")")
	return b.String()
}

// formatLiteral shows a value the way our README says it should look
func formatLiteral(value any) string {
	switch v := value.(type) {
	case nil:
		return "bakante"
	case bool:
		if v {
			return "huo"
		}
		return "indi"
	case float64:
		text := strconv.FormatFloat(v, 'f', -1, 64)
		// whole numbers always keep a decimal, so 2 prints as 2.0
		if !strings.Contains(text, ".") {
			text += ".0"
		}
		return text
	case string:
		return v
	}
	return ""
}
