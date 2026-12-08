# Sakay

## Creators
- Arellano, Junel (`@junel-a`)
- Vincoy, Claire Dane (`@cdvincoy`)

## Overview
Sakay is a dynamically typed scripting language. Its keywords are Hiligaynon words with a jeepney theme (`karga`, `biyahe`, `ruta`, `lugar`), so Ilonggo learners can learn code using words they already know. It is made for learning core programming ideas, including variables, conditions, loops, and functions. It uses simple C-style symbols (braces, parentheses, semicolons, '//' comments) so it stays easy to scan, parse, evaluate, and build. Overall, writing Sakay feels like a small, readable C-like language with a local vocabulary.

## Host language and build
- Host language: Go 1.26.7
- Version metadata: `go.mod`
- Build: `./build.sh`
- `build.sh` compiles `cmd/interpreter` into `build/interpreter`
- `./run` launches that binary
- Run `./build.sh` once after cloning and after every code change before using `./run`, since `./run` only launches the last build.

## Running it

| Command | What it does |
| --- | --- |
| `./run --tokenize <file>` | Prints the token stream of a file, one token per line. |
| `./run --parse <file>` | Prints one parse tree per expression, in prefix form.  |
| `./run --eval <file>` | Evaluates each expression in a file and prints one result per expression. |
| `./run <file>` | Runs a program: parses the whole file first, then executes it. Only `singgit` prints. |
| `./run` | Starts the REPL: variables survive across lines, bare expressions print their value, and an error prints and returns the prompt. |

Exit codes: 0 when the program ran, 65 when it is rejected before running (lexical or syntax error), 70 for runtime errors.

## File extension

`.sky` (matches the `ext` field in every `tests/lab*/manifest.json`).

## Lexical structure

### Keywords

| Keyword | Purpose |
| --- | --- |
| `karga` | declares a variable |
| `singgit` | prints a value |
| `kon` | starts a condition |
| `kundi` | alternative branch of a condition |
| `libot` | loop while a condition holds |
| `biyahe` | counted loop |
| `ruta` | declares a function |
| `lugar` | returns a value from a function |
| `huo` | boolean true |
| `indi` | boolean false |
| `bakante` | the absence of a value |
| `kag` | logical and |
| `ukon` | logical or |

Keywords are case-sensitive and cannot be used as identifiers.

### Operators

| Operator | Category | Operands | Associativity | Precedence |
| --- | --- | --- | --- | --- |
| `=` | assignment | binary (target must be a variable) | right | 0 (loosest) |
| `ukon` | logical | binary | left | 1 |
| `kag` | logical | binary | left | 2 |
| `==` `!=` | comparison | binary | left | 3 |
| `<` `<=` `>` `>=` | comparison | binary | left | 4 |
| `+` | arithmetic | binary | left | 5 |
| `-` | arithmetic | binary and unary | left (binary), right (unary) | 5 (binary), 7 (unary) |
| `*` `/` | arithmetic | binary | left | 6 |
| `!` | logical | unary | right | 7 |


Punctuation tokens: `(` `)` `{` `}` `,` `.` `;`

Two-character operators use maximal munch: `==`, `!=`, `<=`, `>=` are checked before `=`, `!`, `<`, `>`.

### Literals

| Kind | Syntax | Produces |
| --- | --- | --- |
| number | integer `42` or decimal `3.14` | a 64-bit floating point number (all numbers are floats) | 
| string | `"hello"`, escapes `\n` `\t` `\"` `\\`, single line only | a string |
| boolean | `huo`, `indi` | true, false |
| nil | `bakante` | the nil value | 

Number rules: a dot belongs to a number only when a digit follows it. `.5` scans as `DOT` then `NUMBER`, and `5.` scans as `NUMBER` then `DOT`. There are no negative literals; `-` is a separate operator token.

String rules: a string cannot span lines (a new line before the closing quote is an unterminated string). The lexeme keeps the raw text including quotes and backslashes and the literal holds the value with escapes translated. Any other escape (such as `\q`) is an error.

### Identifiers 

- Start characters: ASCII letters and `_`
- Continue characters: ASCII letters, digits, and `_`
- Case-sensitive: yes (`Karga` is an identifier, `karga` is a keyword)
- The whole word is scanned first, then looked up in the keyword table, so `konsulta` is one identifier and not `kon` + `sulta`.
- An identifier cannot start with a digit. `3abc` scans as `NUMBER 3` followed by `IDENTIFIER abc`.
- Only ASCII letters are allowed (no accented letters).

### Comments 

- Line comments: `//` to the end of the line 
- Block comments: not supported
- Nesting: not applicable
- Harness note: from Lab 3 onward, `comment_prefix` in `tests/lab*/manifest.json` is `//` 

## Whitespace and termination

- Whitespace significant: No. Spaces, tabs, and carriage returns only separate tokens. Newlines are skipped but counted for line numbers.
- Statement terminator: (`;`) ends an expression. It is required in files and optional for the last expression typed in the REPL.
- Block delimiters: `{ }`
- Grouping delimiters: parentheses `( )`

## Token output format

```
Token(type=NUMBER, lexeme=4, literal=4, line=1)
```
- `type`: the token category, as named in `token.go`
- `lexeme`: the exact text from the source (empty for `EOF`)
- `literal`: the value for numbers and strings, `null` for everything else. Numbers print without a trailing `.0` (`4`, not `4.0`). String literals print without quotes, and escapes are shown as text (`\n`, `\t`, `\\`, `\"`) so every token stays on one line.
- `line`: the line the token appears on 

## Grammar

### Context-Free Grammar

The following grammar represents the syntax currently implemented by the parser as of Lab 5. It is written in EBNF notation. 

```
program                 -> declaration* EOF
declaration             -> funDecl | varDecl | statement
funDecl                 -> "ruta" IDENTIFIER "(" parameters? ")" block
parameters              -> IDENTIFIER ( "," IDENTIFIER )*
varDecl                 -> "karga" IDENTIFIER ( "=" expression )? ";"
statement               -> exprStmt | ifStmt | whileStmt | forStmt | returnStmt | printStmt | block
exprStmt                -> expression ";"
ifStmt                  -> "kon" "(" expression ")" statement ( "kundi" statement )?
whileStmt               -> "libot" "(" expression ")" statement
forStmt                 -> "biyahe" "(" ( varDecl | exprStmt | ";" ) expression? ";" expression? ")" statement
returnStmt              -> "lugar" expression? ";"
printStmt               -> "singgit" expression ";"
block                   -> "{" declaration* "}"

expression              -> assignment
assignment              -> IDENTIFIER "=" assignment | or
or                      -> and ("ukon" and )*
and                     -> equality ("kag" equality )*
equality                -> comparison ( ( "!=" | "==") comparison )*
comparison              -> term ( ( ">" | ">=" | "<" | "<=" ) term )*
term                    -> factor ( ("-" | "+") factor )*
factor                  -> unary ( ("/" | "*") unary )*
unary                   -> ( "!" | "-" ) unary | call
call                    -> primary ( "(" arguments? ")" )*
arguments               -> expression ( "," expression )*
primary                 -> "huo" | "indi" | "bakante" | NUMBER | STRING | IDENTIFIER | "(" expression ")"
```

The grammar uses the following notation:
- -> means "is defined as".
- | represents alternatives.
- `*` means zero or more repetitions. 
- Parentheses group grammar elements.
- Quoted words and symbols represent literal tokens.

A program is a list of declarations. A declaration is a function declaration (`ruta`), a variable declaration (`karga`), or a statement. A statement is an expression statement, a `kon`, `libot`, `biyahe`, `lugar` or `singgit` statement, or a block.

Where each form is legal:
- `karga` is a declaration, so it can appear at the top of a file or inside a block.
- `singgit` and expression statements can appear anywhere a statement can, including inside blocks.
- A block `{ ... }` can appear wherever a statement can, and blocks can nest to any depth.
- Assignment is an expression, so it can appear inside other expressions: `karga c = (a = 7);` is valid.
- The target of an assignment must be a variable. `1 + 2 = 3;` is a syntax error (`Invalid assignment target.`, exit 65).
- `ruta` and `karga` are declarations, so they can appear at the top of a file or inside a block. They cannot be the direct body of a `kon` or `libot` without braces.
- `lugar` is only legal inside a `ruta` body. Anywhere else it is a syntax error (`Can't return from top-level code.`, exit 65).
- `biyahe` is not a separate node: the parser rewrites it as a block holding a `libot` (see Control flow and functions).
- A call is any expression followed by `( arguments )`, so `f(1)(2)` is a call on the result of a call.

In the REPL, the final `;` may be left out.

### Operator Precedence and Associativity

Operators are evaluated according to their precedence, from lowest to highest:

| Precedence | Operators | Associativity |
| --- | --- | --- |
| 0 (loosest) | `=` (assignment) Right |
| 1 | ukon (OR) | Left |
| 2 | kag (AND) | Left |
| 3 | ==, != | Left |
| 4 | >, >=, <, <= | Left |
| 5 | +,- (binary) | Left |
| 6 | *,/ | Left |
| 7 | !,- (unary) | Right |
| 8 | `f(x)` (call) | Left |
| 9 (highest) | Literals, variables and grouping | - |

The parser enforces precedence through its recursive-descent parsing functions. Each function delegates to the next higher-precedence level. 

Binary operators at the same precedence level are left-associative. For example:

`10 - 5 - 2;`

Is parsed as: 

```
(- (- 10.0 5.0) 2.0)
```

Unary operators use recursive parsing, allowing multiple unary operators to be nested. Parentheses allow expressions to be explicitly grouped and override the default operator precedence. 


## Parse output format

`(+ 1.0 (* 2.0 3.0))`

- Prefix parenthesized form: the operator comes first, then its operands.
- Groupings print as: `(group x)`, for example, `(* (group (+ 1.0 2.0)) 3.0)`.
- Numbers print as: always with a decimal point (`42.0`, `3.5`).
- Strings print as: their value without quotes (`sakay`).
- `huo`, `indi`, and `bakante` print as themselves.

### Separator rule
- A `;` ends an expression and `--parse` prints one output line per expression. 
- An expression can span several lines, because only `;` separates them.
- In the REPL, the final `;` is optional.
- An empty file, or a file with only a comment, is valid: empty output and exit 0.  

## Semantics

### Values and types
Sakay is dynamically typed: a value carries its type at runtime. There are four kinds of value: numbers, strings, booleans (`huo`, `indi`), and nil (`bakante`). In Go they are held in `type Value any`, which only ever contains a `float64`, `string`, `bool`, or `nil`. The scanner already stores literals this way, so no wrapping is needed, and a type switch asks a value what it is.


### Value printing
- Numbers: a trailing `.0` is dropped, so `2 + 3` prints `5` and `7 / 2` prints `3.5`. `--parse` still prints `5.0` in trees, which is a different output.
- Nil: `bakante`
- Booleans: `huo` and `indi`
- Strings: without quotes, so `"hi" + " there"` prints `hi there`


### Truthiness
Only `indi` and `bakante` are falsey. Every other value is truthy, including `0` and the empty string. One function, `isTruthy`, is used everywhere.

### Operator semantics
- Arithmetic (`-`, `*`, `/`): numbers only. Otherwise, a runtime error. Operands must be numbers.
- Negation (`-x`): a number only. Otherwise, a runtime error: `Operand must be a number`.
- `+` on strings: two numbers add and two strings join. Anything else is a runtime error: `Operands must be two numbers or two strings.`
- Mixed types: `"a" + 1` is an error, which keeps types honest.
- Comparison (`<`, `<=`, `>`, `>=`): numbers only. Otherwise: `Operands must be numbers.`
- Equality across types: works on any pair. Different types are `indi`, so `1 == "1"` and `huo == 1` are `indi`. Strings compare by value, and two `bakante` are equal.
- Division by zero: a runtime error, `Division by zero.`, exit 70. We reject it instead of producing `Infinity`, so the language never invents a value.
- Evaluation order: the left operand first, then the right.
- `kag`: If the left operand is falsey, return it without evaluating the right side. Otherwise, evaluate and return the right operand.
- `ukon`: If the left operand is truthy, return it without evaluating the right side. Otherwise, evaluate and return the right operand.
- Both operators return an operand itself, not a forced boolean.

### Runtime errors
Runtime errors use the format `[line N] Runtime error: message` and are written to stderr. In file mode, `--eval` exits with code 70. Values printed before the error are kept. In the REPL, the error is printed and execution continues.

### Scope and bindings
- Redeclaration in the same scope: allowed. The new value replaces the old one (`karga x = 1; karga x = 2;` leaves `x` as 2).
- Uninitialized variable holds: `bakante`. `karga x;` creates `x` holding nil.
- Shadowing: an inner `karga x` hides the outer `x` until the block ends. The outer `x` is untouched.
- Undefined name: a runtime error, `Undefined variable 'x'.`, exit 70 in a file. The REPL prints it and the prompt returns.

Reasons:
- Redeclaration is allowed because it is the simplest rule, it matches Lox, and it is documented and tested.
- Nil is the simplest answer for "no initializer".
- Undefined names are caught at run time so that recursion works in Lab 5 without a separate resolver pass.

### Paradigm and mutability
Sakay is imperative: bindings can change. `x = 5;` updates an existing variable. Assignment is an expression and is right-associative, so `a = b = 4;` works. Assignment only updates a variables that already exists, and never creates one, so a misspelled name is an error and not a new variable.

### Scope rule
Lexical (static) scope. A name is looked up in the current scope first, then in each enclosing scope going outward, following the nesting of the source code. `karga` always creates a binding in the current scope and never looks outward. Assignment always searches outward and never creates anything. Functions follow the same rule: a function looks names up starting from where it was declared, not from where it is called. `tests/lab5/lexical_scope_proof.sky` shows the difference.

### Visibility, storage lifetime, and binding time
- Visibility: a variable is visible from its declaration to the end of its block.
- Storage lifetime: stack-dynamic. A variable's storage begins when `karga` runs and ends when its block ends. There is one environment per block entry. A function keeps the environment it was declared in (a closure), so an environment can outlive its block for as long as a function still refers to it.
- Binding time: a name is bound to a storage cell when `karga` runs, at run time. A variable's type is bound by its current value, so it can change: `karga x = 1; x = "a";` is legal.
- Leaving a block restores the previous scope, even when a runtime error occurs, so the REPL stays usable.

### Output
`singgit expr;` evaluates the expression and prints its value. In a file, only `singgit` prints: a bare expression statement is evaluated and its value is dropped. In the REPL, a bare expression also prints its value.

### Control flow and functions
Conditions use the same truthiness as everywhere else: only `indi` and `bakante` are false, so `0` and `""` count as true.

- `kon (condition) statement kundi statement` runs one branch. The `kundi` part is optional.
- `libot (condition) statement` checks the condition before every repetition, so the body can run zero times.
- `biyahe (start; condition; step) statement` has every part optional. The parser rewrites it as `{ start; libot (condition) { body; step; } }`, so the evaluator has no separate case for it. A missing condition means always true. The `start` lives in its own block, so a `karga` there is gone after the loop.
- `ruta name(a, b) { ... }` declares a function and binds its name in the current scope, like `karga`. A function is a value: it can be stored, passed in, returned, and called right away, as in `makeAdder(10)(1)`.
- `lugar value;` leaves the function with that value. `lugar;` leaves with `bakante`.
- A call works out the callee first, then the arguments from left to right, then checks that the callee is a function and that the argument count matches.
- Parameters are copies of the argument values. Assigning to a parameter never changes the caller's variable.
- Each call gets a fresh environment whose parent is the environment where the function was declared, not the caller's. This is what makes the scope lexical.
- At most 1000 calls can be waiting at once. Past that the run stops with `Stack overflow.` instead of crashing.
- Functions print as `<ruta name>` and native functions as `<native name>`.

Answers to the open design questions:

- Logical operators return: the operand that decided the result, not always `huo` or `indi`. `bakante ukon "default"` gives `"default"` and `indi kag 1` gives `indi`. The right side is not evaluated when the left side already decides.
- Dangling else binds to: the nearest `kon`. In `kon (a) kon (b) x; kundi y;` the `kundi` belongs to `kon (b)`.
- Closure capture of a loop variable: the loop variable belongs to the whole `biyahe`, so every closure made inside the loop shares one variable and sees its final value after the loop (`tests/lab5/loop_closure.sky`).
- Function with no return statement produces: `bakante`.
- Arity mismatch: a runtime error `Expected N arguments but got M.` (exit 70), for functions written in Sakay and native functions alike.
- Calling something that is not a function: a runtime error `Can only call functions.` (exit 70).

## Native functions
Natives are written in Go and placed in the global scope before the program starts, so they are called like any other function and their argument count is checked the same way. A program can hide one with its own `karga` or `ruta`.

| Name | Arguments | Returns | Notes |
| --- | --- | --- | --- |
| `oras` | 0 | numero | Seconds since 1970, with a fraction. It changes on every call, so compare values and do not print them |
| `tipo` | 1 | teksto | The type of the value: `numero`, `teksto`, `boolean`, `bakante` or `ruta` |
| `teksto` | 1 | teksto | The value as text, in the same form `singgit` prints it |

## Errors and diagnostics
Message format (written to stderr, scanning continues so several errors can be reported in one run):

```
[line 1] Error: Unexpected character '@'.
[line 1] Error: Unterminated string.
[line 1] Error: Invalid escape sequence '\q'.
[line 1] Error at ';': Expect ')' after expression.
[line 1] Error at ';': Expect expression.
[line 1] Runtime error: Operands must be two numbers or two strings.
[line 1] Runtime error: Operand must be a number.
[line 1] Error at ';': Expect variable name.
[line 2] Error at 'singgit': Expect ';' after variable declaration.
[line 1] Error at end: Expect '}' after block.
[line 1] Error at '=': Invalid assignment target.
[line 1] Runtime error: Undefined variable 'x'.
[line 1] Error at 'lugar': Can't return from top-level code.
[line 1] Error at ';': Expect ')' after arguments.
[line 1] Error at '(': Expect function name.
[line 2] Runtime error: Can only call functions.
[line 2] Runtime error: Expected 2 arguments but got 1.
[line 1] Runtime error: Stack overflow.

```

When any error is found, nothing is written to stdout and the exit code is 65. In the REPL, the error is printed and the prompt returns. Runtime errors are handled separately, as described under Runtime errors in the Semantics section.

| Failure | Exit code |
| --- | --- |
| lexical error (unexpected character, unterminated string, invalid escape) | 65 |
| syntax error | 65 |
| runtime error | 70 |

## Testing conventions 

| Folder | Activity | Mode | Flag |
| --- | --- | --- | --- |
| tests/lab1 | Scanner | sidecar | --tokenize | 
| tests/lab2 | Parser | sidecar | --parse |
| tests/lab3 | Evaluator | inline | --eval |
| tests/lab4 | Context | inline | none |
| tests/lab5 | Functions | inline | none |

Lab 1 tests (`tests/lab1/`):
- `keywords`: every keyword, plus identifiers that start with a keyword `(konsulta)` or contain digits and `_`
- `operators`, `punctuation`, `numbers`: single and multi-character operators, punctuation, integers, and decimals
- `comments`: line comments, including one at the end of a file with no trailing newline
- `whitespace`, `empty`: whitespace and line counting, and an empty file (only `EOF`)
- `strings/strings`: empty string, plain string, and an escape
- Rejections (empty `.expected`, `.exit` = 65): `strings/unterminated`, `strings/badescape`, `strings/badchar`

Lab 2 tests (`tests/lab2/`):
- `literals`: every literal type, one per line
- `precedence`: quality, comparison, term, and factor in the right order
- `left_assoc`: `-` and `/` group from the left
- `grouping`: a group that changes the tree, nested groups, and a redundant group
- `unary`: chained unary operators, and unary binding tighter that `==`
- `logic`: `kag` binds tighter than `ukon` and comparison binds tighter than both
- `long_mixed`: four or more precedence levels in one expression 
- `multiline`: one expression spanning two lines
- `empty`, `comment_only`: valid programs with no output and exit 0
- Rejections in `errors/` (empty, `.expected`, `.exit` = 65): `unclosed_paren`, `missing_operand`, `bad_start`, `missing_semicolon`, `extra_paren`

Lab 3 tests (`tests/lab3/`):
- `literals`: evaluates supported literal values.
- `arithmetic`: tests arithmetic operations.
- `strings`: tests string concatenation.
- `comparison`: tests comparison operators.
- `equality`: tests equality and inequality.
- `truthiness`: tests truthy and falsey values.
- `logic`: tests logical operators and short-circuiting.
- `grouping`: tests grouped expressions.
- `long_mixed`: tests expressions combining multiple operators.
- Rejections in `errors/`: `add_number_and_bool`, `compare_string_and_number`, `divide_by_zero`, `negate_string`, `output_before_error`, `static_error`, `subtract_string`

Lab 4 tests (`tests/lab4/`, inline mode, no flag):
- `declare_and_read`, `uninitialized`, `redeclare`, `type_change`: declaring, reading, and replacing values
- `shadowing`, `three_deep`, `nested`, `lookup_outward`: nested scopes and which binding wins
- `assign_outer`, `assign_inner`, `assign_expression`: assignment reaches the right scope, and works inside an expression
- `print_values`, `expression_statement`, `empty_block`: output rules and silent files (`expect nothing`)
- Errors in `errors/`: `undefined_read`, `undefined_assign`, `scope_ended` (exit 70), and `missing_semicolon_var`, `missing_var_name`, `unclosed_block`, `invalid_target`, `unclosed_group` (exit 65)

Lab 5 tests (`tests/lab5/`, inline mode, no flag):
- `if_else`, `else_if`, `nested_if`, `dangling_else`, `no_else`: branches, chains, and which `kon` owns a `kundi`
- `while_loop`, `while_zero`, `for_loop`, `for_empty_clauses`: repetition, including zero repetitions and a `biyahe` with parts left out
- `short_circuit_and`, `short_circuit_or`, `logical_values`: the right side is skipped, and the deciding operand is returned
- `function_declaration`, `function_one_parameter`, `function_multiple_parameters`, `function_return`, `function_implicit_return`, `function_bare_return`, `function_nested_calls`, `function_as_value`: declaring, calling, and returning
- `function_closure`, `function_closure_state`, `function_independent_closures`, `loop_closure`: closures keep their state, each closure has its own copy, and closures made in a loop share the loop variable
- `recursion`, `mutual_recursion`, `higher_order`, `fresh_locals`, `lexical_scope_proof`, `natives`: recursion, passing functions, locals per call, the scope rule, and native functions
- Runtime errors (exit 70): `function_wrong_arity`, `function_not_callable`, and in `errors/` `too_few_args`, `too_many_args`, `not_callable`, `native_arity`, `stack_overflow`, `undefined_in_function`, `for_variable_scope`
- Syntax errors (exit 65): `function_return_outside`, and in `errors/` `top_level_return`, `call_missing_paren`, `unclosed_function`

`tests/lab0/hello.sky` is now a real program that prints `Lab 0 Complete` through `singgit`.

Run locally with:

```bash
curl -sSL -o run_tests.py https://raw.githubusercontent.com/WhiteLicorice/cmsc-124-harness/v1.1/run_tests.py
./build.sh
python3 run_tests.py tests/lab1
```

## Sample code

### Lab 1

```
karga x = 4
```
Output (`./run --tokenize`):
```
Token(type=VAR, lexeme=karga, literal=null, line=1)
Token(type=IDENTIFIER, lexeme=x, literal=null, line=1)
Token(type=EQUAL, lexeme==, literal=null, line=1)
Token(type=NUMBER, lexeme=4, literal=4, line=1)
Token(type=EOF, lexeme=, literal=null, line=1)
```
Programs cannot be executed yet; only tokenizing works in Lab 1.

### Lab 2

Parsing (`./run --parse`):
```
1 + 2 * 3;
(1 + 2) * 3;
```

Output: 
```
(+ 1.0 (*2.0 3.0))
(* (group (+ 1.0 2.0)) 3.0)
```

### Lab 3

Evaluation (`./run --eval`):
```
3 + 4 * 2;          // expect: 11
"a" + "b" + "c";       // expect: abc
```

Output:
```
11
abc
```

### Lab 4: running a program

`examples/fare_rush.sky` calculates a jeepney fare. A rush hour surcharge changes `fare` with an assignment, and a student discount of 4 exists only inside a block, so the normal discount of 2 is back after the block ends. More programs are in `examples/`.

```
karga baseFare = 13;
karga extraFare = 5;
karga discount = 2;

karga fare = baseFare + extraFare;
singgit "Regular fare:";
singgit fare;

fare = fare + 2;
singgit "Rush hour fare:";
singgit fare;

{
  karga discount = 4;
  karga studentFare = fare - discount;
  singgit "Student fare:";
  singgit studentFare;
}

singgit "Normal discount:";
singgit discount;
```

Output of `./run examples/fare_rush.sky`:
```
Regular fare:
18
Rush hour fare:
20
Student fare:
16
Normal discount:
2
```

### Lab 5: functions and closures

`examples/trip.sky` uses most of Lab 5 in one program: a function for the fare, a recursive total, a closure that counts passengers, a `biyahe` loop over the stops, and the native functions `teksto` and `tipo`.

```
// A jeepney trip: fares by distance, a student discount,
// a recursive total, and a counter that remembers who boarded.

// 13 pesos for the first 4 km, then 2 more for each extra km
ruta fare(km) {
    kon (km <= 4) lugar 13;
    lugar 13 + (km - 4) * 2;
}

// students pay 20 percent less
ruta studentFare(km) {
    lugar fare(km) * 0.8;
}

// adds up the fares of stops 1 up to n, by calling itself
ruta totalFares(n) {
    kon (n == 0) lugar 0;
    lugar fare(n) + totalFares(n - 1);
}

// each call to makeBoardingCounter gives a counter with its own count
ruta makeBoardingCounter() {
    karga boarded = 0;
    ruta board() {
        boarded = boarded + 1;
        lugar boarded;
    }
    lugar board;
}

karga boardPassenger = makeBoardingCounter();

singgit "Trip start";
biyahe (karga stop = 1; stop <= 6; stop = stop + 1) {
    karga number = boardPassenger();
    singgit "Stop " + teksto(stop) + ": fare " + teksto(fare(stop)) + ", passenger " + teksto(number);
}

singgit "Student fare for 10 km: " + teksto(studentFare(10));
singgit "Total of the first 5 fares: " + teksto(totalFares(5));
singgit "Type of fare: " + tipo(fare);
```

Output of `./run examples/trip.sky`:
```
Trip start
Stop 1: fare 13, passenger 1
Stop 2: fare 13, passenger 2
Stop 3: fare 13, passenger 3
Stop 4: fare 13, passenger 4
Stop 5: fare 15, passenger 5
Stop 6: fare 17, passenger 6
Student fare for 10 km: 20
Total of the first 5 fares: 67
Type of fare: ruta
```

## Design rationale

Sakay is built around the jeepney ride, so its keywords follow a trip. `karga` loads a value onto the jeepney, `ruta` is a route that can be taken again and again, and `lugar` is what a passenger says to get off, which is why it returns from a function. We used Hiligaynon words so Ilonggo learners can read code with words they already say every day.

We kept C-style symbols (braces, parentheses, semicolons, `//` comments) so the structure stays familiar and the scanner and parser stay small enough to finish in one semester. Whitespace has no meaning, so a learner's indentation can never change what a program does.

All numbers are floating point so the language has one numeric type. Strings stay on one line so line counting and error reports stay simple. Keywords are lowercase and case-sensitive, so a name like `Karga` is still a normal identifier. Statements end with `;` so an expression can span several lines and the REPL can make the last one optional. `kag` binds tighter than `ukon`, as `and` does over `or` in C-style languages and both sit below equality so a comparison needs no parentheses. We print groups a `(group ...)` and numbers with a decimal point so the tree format is unambiguous.

## Known limitations
- Identifiers are ASCII only.
- Error messages report the line but not the column.
- Strings cannot span lines and there are no block comments.
- All numbers are floating point, so there are no integer-only values.
- Strings print without quotes in `--parse`, so the strings `"huo"` and the keyword `huo` print the same.
- There is no `break`, `continue` or anonymous function. A function must be declared with `ruta` and a name.
- A function looks names up when it is called, so a `karga` written later in the same scope is visible to a function declared earlier in that scope.
- Calls nested more than 1000 deep stop with `Stack overflow.`
- `--tokenize`, `--parse` and `--eval` still work on expressions only. Statements and functions run through `./run <file>` and the REPL.

## Changelog

| Activity | What changed in the language |
| --- | --- |
| Lab 1 | Defined keywords (Hiligaynon), operators, punctuation, number and string literals (4 escapes, single line), identifiers, `//` comments, token output format, and lexical errors with exit code 65. |
| Lab 2 | Added expressions: literals, unary, binary, and grouping, with `ukon` and `kag` for or and and. `;` ends an expression. Defined the grammar, precedence, and parse output format. |
| Lab 3 | Added expression evaluation, runtime values, truthiness, operator semantics, value printing, and runtime error handling. |
| Lab 4 | Added statements and state: `singgit` output, `karga` variables, assignment (right-associative, an expression), and `{ }` blocks with lexical scope. Plain `./run <file>` now runs programs. Undefined variables are runtime errors (exit 70). |
| Lab 5 | Added control flow and functions: `kon`/`kundi`, `libot`, `biyahe` (rewritten into `libot` by the parser), `ruta` declarations, `lugar`, calls on any expression, closures that keep the scope they were declared in, three native functions (`oras`, `tipo`, `teksto`), arity checks, and a call depth limit of 1000. |