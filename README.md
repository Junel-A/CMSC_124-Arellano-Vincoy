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
| `./run` | Starts the REPL: evaluates each expression you type and prints its value. The final `;` is optional. A runtime error prints its message and the prompt returns. |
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

The following grammar represents the syntax currently implemented by the Lab 2 parser. It is written in EBNF notation. 

```
program                 -> declaration* EOF
declaration             -> varDecl | statement
varDecl                 -> "karga" IDENTIFIER ( "=" expression )? ";"
statement               -> exprStmt | printStmt | block
exprStmt                -> expression ";"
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
unary                   -> ( "!" | "-" ) unary | primary
primary                 -> "huo" | "indi" | "bakante" | NUMBER | STRING | IDENTIFIER | "(" expression ")"
```

The grammar uses the following notation:
- -> means "is defined as".
- | represents alternatives.
- `*` means zero or more repetitions. 
- Parentheses group grammar elements.
- Quoted words and symbols represent literal tokens.

A program is a list of declarations. A declaration is either a variable declaration (`karga`) or a statement. A statement is an expression statement, a `singgit` statement, or a block.

Where each form is legal:
- `karga` is a declaration, so it can appear at the top of a file or inside a block.
- `singgit` and expression statements can appear anywhere a statement can, including inside blocks.
- A block `{ ... }` can appear wherever a statement can, and blocks can nest to any depth.
- Assignment is an expression, so it can appear inside other expressions: `karga c = (a = 7);` is valid.
- The target of an assignment must be a variable. `1 + 2 = 3;` is a syntax error (`Invalid assignment target.`, exit 65).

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
| 8 (highest) | Literals, variables and grouping | - |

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
Lexical (static) scope. A name is looked up in the current scope first, then in each enclosing scope going outward, following the nesting of the source code. `karga` always creates a binding in the current scope and never looks outward. Assignment always searches outward and never creates anything. Lab 5 will compare this with caller-based lookup.

### Visibility, storage lifetime, and binding time
- Visibility: a variable is visible from its declaration to the end of its block.
- Storage lifetime: stack-dynamic. A variable's storage begins when `karga` runs and ends when its block ends. There is one environment per block entry. There are no closures until Lab 5, so nothing outlives its block.
- Binding time: a name is bound to a storage cell when `karga` runs, at run time. A variable's type is bound by its current value, so it can change: `karga x = 1; x = "a";` is legal.
- Leaving a block restores the previous scope, even when a runtime error occurs, so the REPL stays usable.

### Output
`singgit expr;` evaluates the expression and prints its value. In a file, only `singgit` prints: a bare expression statement is evaluated and its value is dropped. In the REPL, a bare expression also prints its value.

### Control flow and functions
(Lab 5)

- Logical operators return:
- Dangling else binds to:
- Closure capture of a loop variable:
- Function with no return statement produces:
- Arity mismatch:

## Native functions
(Lab 5)

| Name | Arguments | Returns | Notes |
| --- | --- | --- | --- |
| name | count | type | caveats |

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

## Design rationale

Sakay is built around the jeepney ride, so its keywords follow a trip. `karga` loads a value onto the jeepney, `ruta` is a route that can be taken again and again, and `lugar` is what a passenger says to get off, which is why it returns from a function. We used Hiligaynon words so Ilonggo learners can read code with words they already say every day.

We kept C-style symbols (braces, parentheses, semicolons, `//` comments) so the structure stays familiar and the scanner and parser stay small enough to finish in one semester. Whitespace has no meaning, so a learner's indentation can never change what a program does.

All numbers are floating point so the language has one numeric type. Strings stay on one line so line counting and error reports stay simple. Keywords are lowercase and case-sensitive, so a name like `Karga` is still a normal identifier. Statements end with `;` so an expression can span several lines and the REPL can make the last one optional. `kag` binds tighter than `ukon`, as `and` does over `or` in C-style languages and both sit below equality so a comparison needs no parentheses. We print groups a `(group ...)` and numbers with a decimal point so the tree format is unambiguous.

## Known limitations
- Identifiers are ASCII only.
- Error messages report the line but not the column.
- Strings cannot span lines and there are no block comments.
- All numbers are floating point, so there are no integer-only values.
- Only expressions are supported. Statements, variables, and assignment are planned for Lab 4.
- Strings print without quotes in `--parse`, so the strings `"huo"` and the keyword `huo` print the same.

## Changelog

| Activity | What changed in the language |
| --- | --- |
| Lab 1 | Defined keywords (Hiligaynon), operators, punctuation, number and string literals (4 escapes, single line), identifiers, `//` comments, token output format, and lexical errors with exit code 65. |
| Lab 2 | Added expressions: literals, unary, binary, and grouping, with `ukon` and `kag` for or and and. `;` ends an expression. Defined the grammar, precedence, and parse output format. |
| Lab 3 | Added expression evaluation, runtime values, truthiness, operator semantics, value printing, and runtime error handling. |
| Lab 4 | Added statements and state: `singgit` output, `karga` variables, assignment (right-associative, an expression), and `{ }` blocks with lexical scope. Plain `./run <file>` now runs programs. Undefined variables are runtime errors (exit 70). |