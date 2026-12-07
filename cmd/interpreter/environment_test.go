package main

import "testing"

// envTestToken creates a simple token for looking up a variable by name.
func envTestToken(name string) Token {
	return Token{Lexeme: name}
}

// envTestCheckValue checks whether the retrieved value matches the expected value.
func envTestCheckValue(t *testing.T, got Value, want Value) {
	t.Helper()

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// 1. A variable can be defined and retrieved.
func TestEnvironmentDefineAndGet(t *testing.T) {
	env := NewEnvironment(nil)

	env.Define("x", 10.0)

	got, err := env.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 10.0)
}

// 2. An inner scope can retrieve a variable from its enclosing scope.
func TestEnvironmentGetFromEnclosing(t *testing.T) {
	outer := NewEnvironment(nil)
	inner := NewEnvironment(outer)

	outer.Define("x", 10.0)

	got, err := inner.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 10.0)
}

// 3. An inner variable hides the variable with the same name outside it.
func TestEnvironmentInnerShadowsOuter(t *testing.T) {
	outer := NewEnvironment(nil)
	inner := NewEnvironment(outer)

	outer.Define("x", "outer")
	inner.Define("x", "inner")

	got, err := inner.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	envTestCheckValue(t, got, "inner")

	got, err = outer.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	envTestCheckValue(t, got, "outer")
}

// 4. Assignment updates a variable in the current scope.
func TestEnvironmentAssignInner(t *testing.T) {
	outer := NewEnvironment(nil)
	inner := NewEnvironment(outer)

	inner.Define("x", 10.0)

	err := inner.Assign(envTestToken("x"), 20.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := inner.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 20.0)
}

// 5. Assignment from an inner scope can update an outer variable.
func TestEnvironmentAssignOuter(t *testing.T) {
	outer := NewEnvironment(nil)
	inner := NewEnvironment(outer)

	outer.Define("x", 10.0)

	err := inner.Assign(envTestToken("x"), 20.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := outer.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 20.0)
}

// 6. Assignment must not create a variable that does not exist.
func TestEnvironmentAssignNeverCreates(t *testing.T) {
	env := NewEnvironment(nil)

	err := env.Assign(envTestToken("x"), 10.0)
	if err == nil {
		t.Fatal("expected an error when assigning an undefined variable")
	}

	_, err = env.Get(envTestToken("x"))
	if err == nil {
		t.Fatal("assignment should not have created variable x")
	}
}

// 7. Getting an undefined variable returns an error.
func TestEnvironmentUndefinedGet(t *testing.T) {
	env := NewEnvironment(nil)

	_, err := env.Get(envTestToken("missing"))
	if err == nil {
		t.Fatal("expected an error when getting an undefined variable")
	}
}

// 8. Defining the same name again replaces its value in the same scope.
func TestEnvironmentRedefine(t *testing.T) {
	env := NewEnvironment(nil)

	env.Define("x", 10.0)
	env.Define("x", 20.0)

	got, err := env.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 20.0)
}

// 9. Lookup can travel through three nested scopes.
func TestEnvironmentThreeScopesDeep(t *testing.T) {
	outer := NewEnvironment(nil)
	middle := NewEnvironment(outer)
	inner := NewEnvironment(middle)

	outer.Define("x", 10.0)

	got, err := inner.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envTestCheckValue(t, got, 10.0)
}

// 10. A variable storing nil still exists and can be retrieved.
func TestEnvironmentBakanteValue(t *testing.T) {
	env := NewEnvironment(nil)

	env.Define("x", nil)

	got, err := env.Get(envTestToken("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}
