package main

import "testing"

// Each test below is a table: a list of cases, where every case holds an
// input and the answer we worked out by hand from the decisions table.
// The loop at the end of each test runs the real function on every case
// and fails if the result differs from the answer we wrote.

// TestIsTruthy checks the truthiness rule:
// only nil (bakante) and false (indi) are falsey, everything else is truthy
func TestIsTruthy(t *testing.T) {
	cases := []struct {
		name string // shown in the test output so a failure is easy to find
		in   Value  // the value we give to isTruthy
		want bool   // the answer we expect
	}{
		{"nil is falsey", nil, false},
		{"false is falsey", false, false},
		{"true is truthy", true, true},
		// 0 and "" are falsey in some languages, but not in Sakay
		{"zero is truthy", 0.0, true},
		{"empty string is truthy", "", true},
		{"string is truthy", "hi", true},
		{"number is truthy", 5.0, true},
	}
	for _, c := range cases {
		// t.Run makes each case its own named test
		t.Run(c.name, func(t *testing.T) {
			if got := isTruthy(c.in); got != c.want {
				t.Errorf("isTruthy(%v) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestIsEqual checks the equality rule:
// same type and same value is equal, different types are never equal
func TestIsEqual(t *testing.T) {
	cases := []struct {
		name string
		a, b Value // the two values being compared
		want bool
	}{
		{"nil and nil", nil, nil, true},
		{"nil and false", nil, false, false},
		{"same numbers", 1.0, 1.0, true},
		{"different numbers", 1.0, 2.0, false},
		{"same strings", "a", "a", true},
		{"different strings", "a", "b", false},
		// different types are false, so 1 == "1" is indi
		{"number and string", 1.0, "1", false},
		{"same bools", true, true, true},
		{"bool and number", true, 1.0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isEqual(c.a, c.b); got != c.want {
				t.Errorf("isEqual(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
			}
		})
	}
}

// TestStringify checks how values print:
// nil is bakante, booleans are huo and indi, strings have no quotes,
// and whole numbers drop the trailing .0
func TestStringify(t *testing.T) {
	cases := []struct {
		name string
		in   Value
		want string // the exact text we expect, compared character by character
	}{
		{"nil", nil, "bakante"},
		{"true", true, "huo"},
		{"false", false, "indi"},
		{"string stays raw", "hi", "hi"},
		// --parse prints 5.0, but --eval prints 5, and the README says so
		{"whole number drops .0", 5.0, "5"},
		{"decimal stays", 3.5, "3.5"},
		{"zero", 0.0, "0"},
		{"negative whole number", -2.0, "-2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// %q shows the text in quotes, so an invisible space shows up in a failure
			if got := stringify(c.in); got != c.want {
				t.Errorf("stringify(%v) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
