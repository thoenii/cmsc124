# Viper

## Creators

- Marie Toney Fay S. Gelvezon (@thoenii)
- Aleighia Keith L. Reyes (@akreyes9)

## Overview

Viper is a small, dynamically typed programming language built for writing turn-based, text-only Snake games. It is also an educational interpreter project for CMSC 124, so the syntax stays simple and familiar: variables, expressions, conditions, loops, functions, and output.

A Viper program owns the game loop. Built-in functions (`setup`, `render`, `turn`, `move`, `is_over`, `score`, `input`) let it control a game model written in Go, so the language handles the logic and the runtime handles the board.

## Host language and build

- Host language: Go 1.26.7
- Version metadata: go.mod
- Build: `./build.sh`
- The interpreter can be built from a fresh clone using the provided build script.

## Running it

| Command | What it does |
|---|---|
| `./run <file>` | Executes a program: statements run in order, and only `print` produces output. Available from Lab 4. |
| `./run --tokenize <file>` | Prints the token stream. |
| `./run --parse <file>` | Prints the parsed tree. |
| `./run --eval <file>` | Evaluates each expression and prints its value. Available from Lab 3. |
| `./run` | Starts the REPL. Variables survive between lines. |

Usage:

```
./run <file>
./run [--tokenize | --parse | --eval] <file>
./run
```

With a flag, exactly one flag and one file path are accepted. Without a flag, exactly one file path is accepted. With no arguments, the REPL starts. Any other combination prints the usage message to stderr and exits with code 64.

Exit codes:

| Code | Meaning |
|---|---|
| 0 | accepted, or executed successfully |
| 64 | bad usage, or the file could not be read |
| 65 | static error (lexical or syntax error). Nothing was executed. |
| 70 | runtime error. The program started and then failed. |

Diagnostics go to stderr. Program output goes to stdout.

### Script mode and REPL

| Mode | What gets printed |
|---|---|
| `./run <file>` (script mode) | Only `print` prints. An expression statement such as `1 + 2;` is evaluated and its value is thrown away, so nothing is shown. |
| REPL | A bare expression typed at the prompt prints its value. `print(...)` prints once, not twice. |
| `./run --eval <file>` | Unchanged from Lab 3: each expression's value is printed. |

Script mode and the REPL share one evaluator. File mode creates one interpreter, runs the program, and exits with the right code. The REPL creates one interpreter and feeds it lines, so its variables persist.

## File extension

`.viper` (this must match the `ext` field in every `tests/lab*/manifest.json`).

## Lexical structure

### Keywords

| Keyword | Token | Purpose |
|---|---|---|
| let | LET | declares a variable |
| print | PRINT | outputs a value |
| if | IF | conditional statement |
| else | ELSE | alternative for a conditional statement |
| for | FOR | for-style loop (initializer, condition, increment) |
| while | WHILE | loop that repeats while a condition holds |
| and | AND | logical AND, short-circuits |
| or | OR | logical OR, short-circuits |
| true | TRUE | boolean literal equal to true |
| false | FALSE | boolean literal equal to false |
| nil | NONE | absence of a value |
| fn | FUN | declares a function |
| return | RETURN | returns a value from a function |

### Operators

Precedence is listed from lowest (1) to highest (8).

| Operator | Category | Operands | Associativity | Precedence |
|---|---|---|---|---|
| = | assignment | binary | right | 1 |
| or | logical | binary | left | 2 |
| and | logical | binary | left | 3 |
| == | equality | binary | left | 4 |
| != | equality | binary | left | 4 |
| < | comparison | binary | left | 5 |
| <= | comparison | binary | left | 5 |
| > | comparison | binary | left | 5 |
| >= | comparison | binary | left | 5 |
| + | arithmetic | binary | left | 6 |
| - | arithmetic | binary | left | 6 |
| * | arithmetic | binary | left | 7 |
| / | arithmetic | binary | left | 7 |
| - (negation) | arithmetic | unary | right | 8 |
| ! | logical | unary | right | 8 |

Viper has no increment operator. Use `x = x + 1`.

### Literals

| Kind | Syntax | Produces |
|---|---|---|
| Number | `42`, `3.14` | number value (double-precision float) |
| String | `"hello"`, escapes supported | string value |
| Boolean | `true`, `false` | boolean value |
| Null | `nil` | absence of a value |

Numeric literals may be integers or decimals.
A leading decimal point is not allowed: `.5`
Instead, the value must be written as: `0.5`
A trailing decimal point is also not allowed: `5.`
Instead, it must be written as: `5.0`

Strings may span multiple lines.
The following escape sequences are supported:
- `\n` newline
- `\"` quotation mark
- `\\` backslash

Any other escape sequence (e.g. `\t`) is a scan-time error. The rest of the string is discarded up to its closing quote and scanning resumes after it.

### Identifiers

- Start characters: letters and `_`
- Continue characters: letters, digits, and `_`
- Case-sensitive: yes
- Reserved keywords cannot be used as identifiers

### Comments

- Line comments: `//`
- Block comments: `/* ... */`
- Nesting: not supported
- Harness note: `comment_prefix` in `tests/lab*/manifest.json` is set to `//`.

Comments are scanned and discarded rather than emitted as tokens.

## Whitespace and termination

- Whitespace significant: no, spaces, tabs, and newlines are discarded by the scanner.
- Statement terminator: semicolon `;`
- Block delimiters: braces `{ }`
- Grouping delimiters: parentheses `( )`

## Token output format

Each token prints on its own line:

```
Token(type=<TYPE>, lexeme=<text>, literal=<value or null>, line=<n>)
```

Example for `let x = 42;`:

```
Token(type=LET, lexeme=let, literal=null, line=1)
Token(type=IDENTIFIER, lexeme=x, literal=null, line=1)
Token(type=EQUAL, lexeme==, literal=null, line=1)
Token(type=NUMBER, lexeme=42, literal=42, line=1)
Token(type=SEMICOLON, lexeme=;, literal=null, line=1)
Token(type=EOF, lexeme=, literal=null, line=1)
```

Only NUMBER and STRING tokens carry a literal value. Every other token, including `true`, `false`, and `nil`, prints `literal=null`.

Token types:

- Grouping and punctuation: LEFT_PAREN, RIGHT_PAREN, LEFT_BRACE, RIGHT_BRACE, SEMICOLON, COMMA
- Arithmetic operators: PLUS, MINUS, STAR, SLASH
- Assignment and comparison: EQUAL, EQUAL_EQUAL, BANG, BANG_EQUAL, LESS, LESS_EQUAL, GREATER, GREATER_EQUAL
- Literals and identifiers: IDENTIFIER, STRING, NUMBER
- Keywords: LET, PRINT, IF, ELSE, FOR, WHILE, AND, OR, TRUE, FALSE, NONE, FUN, RETURN
- End marker: EOF

The format is frozen as of Lab 1; changes are recorded in the changelog.

## Grammar

```
program        → declaration* EOF ;

declaration    → funDecl | varDecl | statement ;
funDecl        → "fn" IDENTIFIER "(" parameters? ")" block ;
parameters     → IDENTIFIER ( "," IDENTIFIER )* ;
varDecl        → "let" IDENTIFIER ( "=" expression )? ";" ;

statement      → matched | unmatched ;

matched        → "if" "(" expression ")" matched "else" matched
               | forHead matched
               | whileHead matched
               | block
               | printStmt
               | returnStmt
               | exprStmt ;

unmatched      → "if" "(" expression ")" statement
               | "if" "(" expression ")" matched "else" unmatched
               | forHead unmatched
               | whileHead unmatched ;

forHead        → "for" "(" ( varDecl | exprStmt | ";" )
                 expression? ";" expression? ")" ;
whileHead      → "while" "(" expression ")" ;
block          → "{" declaration* "}" ;
printStmt      → "print" "(" expression ")" ";" ;
returnStmt     → "return" expression? ";" ;
exprStmt       → expression ";" ;

expression     → assignment ;
assignment     → IDENTIFIER "=" assignment | logicOr ;
logicOr        → logicAnd ( "or" logicAnd )* ;
logicAnd       → equality ( "and" equality )* ;
equality       → comparison ( ( "==" | "!=" ) comparison )* ;
comparison     → term ( ( ">" | ">=" | "<" | "<=" ) term )* ;
term           → factor ( ( "+" | "-" ) factor )* ;
factor         → unary ( ( "*" | "/" ) unary )* ;
unary          → ( "!" | "-" ) unary | call ;
call           → primary ( "(" arguments? ")" )* ;
arguments      → expression ( "," expression )* ;
primary        → NUMBER | STRING | "true" | "false" | "nil"
               | IDENTIFIER | "(" expression ")" ;
```

> **Note on `statement`:** the `matched` / `unmatched` split removes the dangling
> else ambiguity. An `else` can only follow a then-branch that is itself matched,
> so it always attaches to the nearest preceding `if` that has no `else`. The
> parser implements this by consuming `else` as soon as a then-branch ends.

> **Note on `call`:** a call is a pair of parentheses applied to whatever
> expression came before them, so `f(1)`, `makeAdder(2)(3)` and `(g)(1)` all
> parse with the same rule.

### Where each form is legal

| Form | Where it is allowed |
|---|---|
| `let` declaration | Only as a `declaration`: at the top level of a program, directly inside a block, or as the initializer slot of a `for` header. It is **not** a statement, so it cannot be the body of an `if`, `while`, or `for` without a block. `if (x) let y = 1;` is a syntax error. |
| `fn` declaration | Only as a `declaration`, like `let`. It cannot be the body of an `if`, `while`, or `for` without a block. |
| `return` | Only inside a function body. A `return` outside a function is a syntax error. |
| `print(...)` | Anywhere a statement is allowed. It needs parentheses and a `;`. |
| Expression statement | Anywhere a statement is allowed. It needs a `;`. |
| Block `{ ... }` | Anywhere a statement is allowed. It nests to any depth. Each block is its own scope. |
| Assignment `x = value` | Anywhere an expression is allowed. It is right-associative, so `a = b = 3;` works, and it produces the assigned value. The left side must be a plain variable name. `1 + 2 = 3;` is a syntax error. |
| Call `f(args)` | Anywhere an expression is allowed. Calls can chain, as in `f()()`. |
| `and` / `or` | Anywhere an expression is allowed. `or` binds looser than `and`, and both bind looser than equality. |
| Variable read | Anywhere an expression is allowed. |

## Parse output format

```
(+ 1.0 (* 2.0 3.0))
```

This is the `--parse` output for `1 + 2 * 3;`.

The parser returns a single `Program` root holding all top-level statements. `--parse` prints exactly one line per top-level statement, in source order. Nested statements (inside a block, `if`, `while`, or `for`) print inline within their parent's line. An empty program prints nothing and exits 0.

An expression statement prints as just its expression, with no wrapper and no trailing `;`. For example, `1 + 2;` prints as `(+ 1.0 2.0)`, while `print(1 + 2);` prints as `(print (+ 1.0 2.0))`.

- Numbers print as: at least one decimal place (`2` prints as `2.0`, `3.14` prints as `3.14`)
- Strings print as: their contents, without quotes
- Booleans print as: `true` / `false`
- Null (`nil`) prints as: `nil`
- Groupings print as: `(group <expr>)`
- Unary expressions print as: `(<op> <expr>)`, e.g. `(- 5.0)`
- Binary expressions print as: `(<op> <left> <right>)`
- Assignments print as: `(= <name> <value>)`
- Statements print as: `(var <name> <init>)`, `(print <expr>)`, `(block ...)`, `(if ...)`, `(while ...)`, `(for ...)`
- Expression statements print as: `<expr>` (no wrapper)

> `--parse` is a debug dump of the tree and its format has been frozen since Lab 2, which is why it prints `2.0` and `nil`. Runtime output (`--eval`, `print`, the REPL) follows the rules under **Value printing** below instead.

## Semantics

Defined in Lab 3, Lab 4, and Lab 5.

### Values and types

Viper is dynamically typed: a value's type is only known at runtime. There are five kinds of value:

| Viper value | Go representation |
|---|---|
| number | `float64` |
| string | `string` |
| boolean | `bool` |
| `null` | Go `nil` |
| function | `*UserFunction` or `*NativeFn` |

The host type is `type Value = any` (in `evaluator/value.go`). Go has no single type that holds all five, so `any` is the uniform storage, a type switch (`v.(type)`) is the runtime interrogation, and a type assertion (`v.(float64)`) converts a value back to a host number for arithmetic.

There is **one numeric type**, a double-precision float. There is no separate integer type, so `7 / 2` is `3.5`.

### Value printing

All runtime output goes through a single function, `evaluator.Stringify`, so `--eval`, `print` and the REPL always format a value the same way.

- Numbers: a trailing `.0` is trimmed, so `2 + 3` prints `5` and `2.5` prints `2.5` (same as jlox).
- Null: prints `null`, although its source keyword is `nil`. (`--parse` prints `nil` because that format was frozen in Lab 2.)
- Strings: print without quotes, so `"hi" + " there"` prints `hi there`.
- Booleans: print `true` / `false`.
- Functions: print as `<fn name>` for user functions and `<native fn name>` for natives.

### Truthiness

`false` and `nil` are falsey. Everything else is truthy, including `0` and the empty string `""` (the same rule Lox uses). So `!nil` is `true`, `!false` is `true`, and `!0`, `!""` and `!"hello"` are all `false`.

### Operator semantics

- Arithmetic: `-`, `*`, `/` and unary `-` work on numbers only. Any other operand type is a runtime error. There is no implicit conversion, so arithmetic with a string is an error.
- `+` on strings: `+` works on two numbers (addition) or two strings (concatenation). Mixed operands, like `"a" + 1`, are a runtime error: `Operands must be two numbers or two strings.`
- Mixed types: there is no coercion anywhere. A number never becomes a string, and a string never becomes a number. Use `str(v)` to convert explicitly.
- Comparison: `<`, `<=`, `>`, `>=` work on numbers only and return a boolean. Comparing a string with a number (or anything that isn't two numbers) is a runtime error.
- Equality across types: `==` and `!=` work on any pair of values and never raise an error. Values of different types are never equal, so `1 == "1"` is `false` and `1 != "1"` is `true`. Strings compare by content, so `"ab" == "ab"` is `true`. `nil == nil` is `true`. A function is equal only to itself (`f == f` is `true`, two different functions are never equal).
- Logical operators: `and` and `or` short-circuit. The right operand is evaluated only if the left one does not already decide the result. `or` returns the left value if it is truthy, otherwise the right value. `and` returns the left value if it is falsey, otherwise the right value. They return the **deciding operand**, not a strict boolean, so `nil or "hi"` is `"hi"` and `1 and 2` is `2`. Truthiness follows the rule above, so `0 and 5` is `5`. An error in a skipped operand never happens: `false and (1 / 0)` is `false`. A chain such as `a or b or c` groups left to right and stops at the first operand that decides the result.
- Division by zero: a runtime error (`Division by zero.`), exit code 70. This also covers `0 / 0`. We chose to reject it, instead of inheriting IEEE 754's `Infinity`, so that no infinity or NaN value ever exists in the language, and `Stringify` never has to print one.
- Evaluation order: left to right. For a binary expression the left operand is evaluated first, then the right, then the operator is applied. Call arguments are also evaluated left to right. Operands are always evaluated before their types are checked. `and` and `or` are the exception, since the right operand may be skipped.
- Type checks: every operator that needs numbers uses one shared helper, so the check and its error message are written once.

### Statements and output

- `let` declares a variable (see **Scope and bindings**).
- `print(expr);` evaluates the expression and prints its value on its own line, using `Stringify`. `print` is a statement, not a function.
- An expression statement evaluates its expression and discards the result. This matters once assignment exists, because `x = 5;` does its work through a side effect.
- A block runs its declarations in order inside a new scope.
- Statements run top to bottom. In file mode, output printed before a runtime error stays printed.

### Scope and bindings

Defined in Lab 4, extended in Lab 5.

**Environments.** Bindings live in environments. An environment holds a table of name to value and a link to the environment that encloses it. The global environment has no enclosing link. Entering a block creates a new environment linked to the current one. Leaving the block restores the previous one, even if a runtime error happened inside the block.

**Scope rule: lexical (static).** The links follow source nesting: a block's environment is enclosed by the environment the block is written inside. A function call's environment is enclosed by the environment where the function was **declared**, not the one it was called from. So a function sees the variables around where it was written, no matter who calls it.

**Which binding wins.** When a name exists in several environments, the innermost one wins. A lookup checks the current environment first, then follows the enclosing links outward. If no environment has the name, it is an error.

**The three operations.**

| Operation | What it does |
|---|---|
| declare (`let x = v;`) | Creates the binding in the **current** environment only. It never looks outward. An inner declaration shadows an outer one without changing it. |
| read (`x`) | Walks outward from the current environment and returns the first match. |
| assign (`x = v`) | Walks outward and changes the first existing match. It **never creates** a binding. |

Declaring creates and assigning updates. This is why `let x` inside a block shadows the outer `x`, while `x = 1` inside a block with no local `x` changes the outer one. A misspelled name in an assignment is an error, not a new variable.

**Redeclaration.** Declaring a name that already exists in the same scope is allowed. The new declaration overwrites the old value in that scope.

**Uninitialized variables.** `let x;` declares `x` without a value. Reading `x` before it has been given a value is a runtime error (decided in Lab 3). Assigning to it gives it a value.

**Undefined variables.** Reading or assigning a name that was never declared is a **runtime** error: the message has a line number on stderr, and file mode exits 70. In the REPL the error is printed and the prompt returns. We chose runtime over a static check so that recursive and mutually recursive functions work without a separate resolution pass.

**Visibility, storage, and mutability.**

| Binding | Becomes visible | Storage begins | Storage ends | Value or type can change? |
|---|---|---|---|---|
| global `let` | after its declaration finishes running | when the declaration runs | when the program (or REPL session) ends | value: yes, by assignment. Type: yes (dynamically typed). |
| `let` inside a block | after its declaration finishes running | when the declaration runs | when the block ends, unless a function captured it | value: yes, by assignment. Type: yes (dynamically typed). |
| function parameter | at the start of the call | when the call begins | when the call ends, unless a function captured it | value: yes, by assignment. Type: yes (dynamically typed). |
| `fn` name | after its declaration runs | when the declaration runs | same as a `let` in that scope | value: yes, it is an ordinary variable. |

Scope (where a name can be seen) and lifetime (how long its storage exists) are not always the same once functions exist. A function keeps the environment it was declared in alive through its closure, so a captured variable lasts as long as the function value can still be reached. Each call gets a fresh environment, so local variables do not persist between calls, and recursive calls do not share parameters. The interpreter stores environments in a Go map and relies on Go's garbage collector, but that is an implementation detail and not something the language promises.

### Control flow and functions

Defined in Lab 5.

#### Conditionals

`if` evaluates its condition using the truthiness rule and runs exactly one branch. If the condition is falsey and there is no `else`, nothing runs. `else if` needs no extra grammar, because an `else` branch is itself a statement. An `else` binds to the nearest unmatched `if`.

#### Loops

`while` checks its condition before every pass, so a condition that is falsey at the start means the body never runs. `for` has three optional clauses, and a missing condition means the loop runs forever. `for` is desugared when it executes into a block holding the initializer followed by a `while` loop whose body is the original body plus the increment. The outer block keeps the loop variable from leaking into the enclosing scope. Both loops follow the Lab 4 scope rules.

#### Logical operators

`and` and `or` are described under **Operator semantics**. They short-circuit and return the deciding operand.

#### Functions

```
fn add(a, b) {
  return a + b;
}
print(add(1, 2)); // 3
```

`fn name(params) { ... }` declares a function. A function is a value stored under its name, so it can be stored in variables, passed as an argument, and returned from another function. Natives work the same way: `let m = move;` is legal.

- **Calls:** `callee(args)`. The callee can be any expression, so `f()()` works. Arguments are evaluated left to right in the caller's environment.
- **Scope:** lexical. A call's environment is enclosed by the environment where the function was declared, not the call site.
- **Fresh state per call:** each call gets its own environment, so locals do not persist between calls and recursion does not share parameters.
- **Return:** `return expr;` ends the call and hands back the value. Bare `return;` and falling off the end both give `null`. A `return` inside a loop or nested `if` still ends the whole call. A `return` outside a function is a syntax error.
- **Arity:** a call with the wrong number of arguments is a runtime error (`Expected N arguments but got M.`), for user functions and natives alike. Calling a value that is not a function is a runtime error (`Can only call functions.`).
- **Closures:** a function keeps the environment it was declared in, so it still sees its captured variables after the enclosing call has ended. Two functions made by separate calls to the same factory have separate captured state.
- **Recursion:** a function sees its own name through the environment it was declared in, so recursion and mutual recursion work as long as both names are declared before the first call runs.

## Native functions

Natives are defined in the global environment before any user code runs, so they are ordinary names. They are checked for arity the same way user functions are.

| Name | Arity | Returns | What it does |
|---|---|---|---|
| `setup(w, h)` | 2 | null | Replaces the game with a new `w` by `h` board. Both must be positive whole numbers, at most 2,147,483,647 (practical board sizes should be much smaller). |
| `render()` | 0 | null | Prints the grid, one character per cell: head `H`, body `o`, apple `*`, empty `.`. |
| `turn(dir)` | 1 | null | `dir` must be a string. `"up"`, `"left"`, `"down"`, `"right"` set the next direction. Invalid strings and non-string arguments raise runtime errors. Reversals are ignored when the snake has more than one cell. |
| `move()` | 0 | null | Moves the snake one cell in its current direction. Hitting a wall or itself ends the game. Eating the apple grows the snake, adds 1 to the score, and places a new apple. |
| `is_over()` | 0 | boolean | `true` after a wall or self collision, or when the board is full. |
| `score()` | 0 | number | Apples eaten. |
| `input()` | 0 | string or null | Reads one line from stdin without the line ending. Returns the null value at end of input; scripts should handle EOF explicitly to avoid looping. |
| `str(v)` | 1 | string | Converts any value to its printed form, since `+` never mixes types: `"Score: " + str(score())`. |

No game exists until `setup()` is called. Game natives other than `setup()` require an initialized game. Calling `setup()` again resets the board and score. The game rules live in package `game`, which imports nothing from the interpreter; the natives are thin wrappers over it.

## Playing Viper Snake

Build and run from the repository root:

```bash
./build.sh
./run snake.viper
```

On Windows PowerShell:

```powershell
go run ./cmd/interpreter snake.viper
```

The default game script uses a 12 × 8 board. Collect apples to grow and increase your score. Hitting a wall or the snake's body ends the game; filling the board also ends the game.

| Key | Action |
|---|---|
| `w` | Up |
| `a` | Left |
| `s` | Down |
| `d` | Right |
| `q` | Quit |

Press Enter after each key. Only lowercase WASD inputs advance the snake; other inputs do not move it. The script maps these keys to the full direction names accepted by `turn()`.

The arcade-style renderer uses terminal colors and Unicode borders when enabled. The original plain-text renderer remains suitable for deterministic Go rendering tests. ANSI colors and Unicode display depend on terminal support.

## Errors and diagnostics

Message format:

```
[line 1] Error: Unexpected character '@'
[line 1] Error at end: Expect ')' after expression.
[line 1] Error at ';': Expect expression.
[line 2] Error at 'print': Expect ';' after variable declaration.
[line 3] Error at '=': Invalid assignment target.
[line 1] Runtime error: Operands must be numbers.
[line 1] Runtime error: Undefined variable 'a'.
```

The first is a lexical error from the scanner. The next four are syntax errors from the parser, which name the offending token (or `end` at end of file). The last two are runtime errors from the evaluator.

| Failure | Exit code |
|---|---|
| lexical error | 65 |
| syntax error | 65 |
| runtime error | 70 |

### Syntax error behavior

The parser does not stop at the first error. After a syntax error it skips tokens until it reaches a likely statement boundary (just after a `;`, or just before a statement keyword such as `let`, `fn`, `print`, `if`, `while`, `for`, `return`, or a brace) and resumes there, so one file can report several errors. Synchronization always consumes at least one token, so it cannot loop forever. To avoid cascading noise, a follow-up error on the same line as the previous reported error is suppressed.

Syntax errors added in Lab 4:

| Situation | Message |
|---|---|
| missing `;` after a variable declaration | `Expect ';' after variable declaration.` |
| missing `;` after an expression statement | `Expect ';' after expression.` |
| missing `;` after a `print` statement | `Expect ';' after value.` |
| missing `}` at the end of a block | `Expect '}' after block.` |
| left side of `=` is not a variable name | `Invalid assignment target.` |

Runtime errors added in Lab 5:

| Situation | Message |
|---|---|
| calling a value that is not a function | `Can only call functions.` |
| wrong number of arguments | `Expected N arguments but got M.` |

If the scanner reports a lexical error, the file is rejected before parsing starts, and the same stdout and exit code rules apply.

### Runtime error behavior

A runtime error is a program that was accepted by the scanner and parser but hit a bad value while running. The evaluator stops and returns the error. It carries the offending token, so the message always includes a line number:

```
[line 3] Runtime error: Operands must be numbers.
```

Messages are written to stderr:

| Situation | Message |
|---|---|
| `-`, `*`, `/`, `<`, `<=`, `>`, `>=` on non-numbers | `Operands must be numbers.` |
| unary `-` on a non-number | `Operand must be a number.` |
| `+` on anything but two numbers or two strings | `Operands must be two numbers or two strings.` |
| division by zero | `Division by zero.` |
| reading or assigning a name that was never declared | `Undefined variable 'x'.` |
| reading a variable declared without a value and never assigned | `Variable 'x' is not initialized.` |

In file mode, execution stops at the first runtime error. Output printed before the error stays printed, and the process exits 70. In the REPL, the error is printed and the prompt returns. The REPL's variables survive the error, and the active scope is restored, so a runtime error inside a block does not leave the session stuck inside that block. Both modes share the same evaluator and differ only in what they do with an error.

A host-language panic or stack trace must never reach the user. Wrong programs produce a runtime error, not a crash.

## Testing conventions

| Folder | Activity | Mode | Flag |
|---|---|---|---|
| tests/lab0 | Hello program | sidecar | none |
| tests/lab1 | Scanner | sidecar | `--tokenize` |
| tests/lab2 | Parser | sidecar | `--parse` |
| tests/lab3 | Evaluator | inline | `--eval` |
| tests/lab4 | Context | inline | none |
| tests/lab5 | Functions | inline | none |
| tests/gameplay | Snake gameplay integration | sidecar | none |

`tests/lab0/hello.viper` is now a real Viper program that prints what `hello.expected` says.

Run locally with:

```bash
curl -sSL https://raw.githubusercontent.com/WhiteLicorice/cmsc-124-harness/v1.1/run_tests.py -o run_tests.py
./build.sh
python3 run_tests.py tests/lab0
python3 run_tests.py tests/lab1
python3 run_tests.py tests/lab2
python3 run_tests.py tests/lab3
python3 run_tests.py tests/lab4
python3 run_tests.py tests/lab5
python3 run_tests.py tests/gameplay
go test ./game -v
```

Inline tests (Lab 3 onward) put the expected result in a comment on the same line as the code. Each error test file holds exactly one error annotation. Expected values are worked out by hand, not copied from the interpreter's output.

Inline annotations:

| Annotation | Checks |
|---|---|
| `// expect: value` | the next stdout line, in order |
| `// expect nothing` | the file intentionally prints nothing |
| `// expect runtime error: message` | a substring of stderr, and exit 70 |
| `// expect error: message` | a substring of stderr, and exit 65 |

Annotate the message text only, never the `[line N]` prefix.

Lab 4 tests cover: shadowing, nested assignment through two scopes, undefined read, undefined assignment, invalid assignment target, missing `;`, several syntax errors in one file, uninitialized read, and a REPL-style check that a runtime error inside a block does not break the scope afterward.

Lab 5 tests cover conditionals (every branch, nested `if`, dangling `else`, `else if` chains), loops (`while` and `for`, zero repetitions, no loop-variable leak), logical operators (short-circuit for both operators, operand values, precedence, chaining, use inside conditions, and an error when the right side does run), and the natives. The short-circuit tests put `1 / 0` on the skipped side, so they can only pass if that side is never evaluated.

### Gameplay testing

The project uses two complementary testing levels:

| Test suite | Purpose | Command |
|---|---|---|
| `game/game_test.go` | Go unit tests of the game model, independent of the interpreter | `go test ./game -v` |
| `tests/gameplay/` | Viper integration tests through the scanner, parser, evaluator and game natives | `python3 run_tests.py tests/gameplay` |

Go tests can control the random seed, apple position and snake coordinates to check movement, growth, collisions, reversal rules, apple placement and rendering. Viper tests exercise the public native API and verify stdout and exit codes. Random apple placement and private game state limit deterministic testing through Viper alone.

#### Windows PowerShell

```powershell
go build -o build/interpreter.exe ./cmd/interpreter
python3 run_tests.py tests/gameplay
go test ./game -v
go test ./game -cover
```

Rebuild the executable after changing interpreter source. Compiled executables and the `build/` directory are generated artifacts and should not be committed.

#### Viper gameplay cases

| Test | Expected behavior |
|---|---|
| `directions.viper` | All four direction commands execute |
| `initialScore.viper` | Initial score is zero |
| `invalidDimensions.viper` | Invalid dimensions cause runtime error 70 |
| `movement.viper` | Normal movement keeps the game active |
| `resetGame.viper` | Setup resets game status and score |
| `setup.viper` | Initializes score and game status |
| `wallCollision.viper` | Wall collision ends the game |

Sidecar mode requires a matching `.expected` file for stdout and optionally an `.exit` file for the expected exit code (default 0). For example:

`setup.viper`:

```js
setup(12, 8);
print(score());
print(is_over());
```

`setup.expected`:

```text
0
false
```

For `invalidDimensions.viper`, use `setup(0, 8);`, an empty `invalidDimensions.expected`, and `invalidDimensions.exit` containing `70`. Sidecar mode does not assert the exact stderr message.

## Sample code

```
let x = 1 + 2 * 3;
print(x);
```

`./run --parse` output:

```
(var x (+ 1.0 (* 2.0 3.0)))
(print x)
```

Scope example:

```
let x = "outer";
{
  let x = "inner";
  print(x);
}
print(x);
```

`./run` output:

```
inner
outer
```

Logical operator example:

```
let name = nil;
print(name or "guest");
print(false and (1 / 0));
```

`./run` output:

```
guest
false
```

Function example:

```
fn makeCounter() {
  let count = 0;
  fn increment() {
    count = count + 1;
    return count;
  }
  return increment;
}

let counter = makeCounter();
print(counter()); // 1
print(counter()); // 2
```

`./run` output:

```
1
2
```

## Design rationale

Viper is a language for a turn-based, text-only Snake game. The Viper program owns the game loop, and built-in functions (`move`, `turn`, `render`, and so on) issue commands to a game model written in Go. The model lives in its own package, `game`, which imports nothing from the scanner, parser, or evaluator, so its rules can be tested in plain Go. The natives are thin wrappers that validate arguments and call one method on the model. The same pattern is used by Karel the Robot and Logo, where the runtime owns the world and the program issues commands.

The language was designed to be dynamically typed and intentionally small enough to implement as an interpreter prototype within three months.

Lab 3 decisions favor strictness over convenience: no implicit conversions, `+` never mixes types, and division by zero is an error. A program that does something surprising fails loudly with a line number instead of quietly producing a value.

Lab 4 continues this. Assignment never creates a variable, so a typo is an error instead of a silent new variable. Undefined names are caught at runtime so that functions can call each other without a separate resolution pass.

Lab 5 keeps the Lox behavior for `and` and `or`: they return the deciding operand instead of a strict boolean. This costs nothing extra to implement, and it makes `or` usable for default values. Functions are lexically scoped and capture their defining environment, which is what makes closures such as `makeCounter` work. Keywords use plain spellings (`let`, `print`, `fn`, `nil`) so the language reads familiarly.

## Known limitations

- No lists or other collection types. Directions are strings.
- One snake, text output only, no real-time input. The game is turn-based.
- `input()` is not supported in the REPL, because the prompt and `input()` would compete for stdin.
- The REPL reads one line at a time, so a statement cannot span several lines.
- `--eval` keeps its Lab 3 behavior and does not run declarations or blocks. Use plain `./run` for full programs.
- Deep recursion is not covered by the gameplay tests; no verified recursion-depth guarantee is documented.

## Changelog

| Activity | What changed in the language |
|---|---|
| Lab 1 | Defined the language identity, file format, lexical structure, token vocabulary, comments, whitespace rules, numeric literal rules, string rules, scanner errors, and token output format. |
| Lab 1 (theme and loops) | Reskinned keyword lexemes to a viper theme (fang, hiss, coil, dead). Added the WHILE token and slither keyword for while-style loops. Added the PLUS_PLUS token for the ++ operator. Implemented translation of string escape sequences (\n, \", \\), with a scan error for any unsupported escape. In Lab 5 the themed spellings were reverted to plain ones (see Lab 5). |
| Lab 2 | Defined the grammar and operator precedence (assignment, equality, comparison, term, factor, unary). Added variable declarations, `hiss(...)` printing, blocks, if/else, `slither` and `coil` loops. Defined the `--parse` output format. The parser now returns a single `Program` root node. Removed the `++` operator and the `PLUS_PLUS` token; `++` now scans as two `PLUS` tokens. |
| Lab 3 | Added the evaluator and runtime values (number, string, boolean, `dead`). Defined value printing (trimmed numbers, `dead`, unquoted strings), truthiness (only `false` and `dead` are falsey), strict typing for operators with no implicit conversion, `+` on two numbers or two strings only, equality across any types (mismatched types are unequal), left-to-right evaluation, and division by zero as a runtime error. Added the runtime error format and exit code 70. `hiss(...)` now prints in `--eval` and the REPL. Added `--eval`. |
| Lab 4 | Plain `./run <file>` now executes programs: statements run in order and only `hiss` prints. Added environments, `fang` declarations, assignment, and blocks with lexical scope (innermost binding wins). Declaring creates a binding in the current scope; assigning only updates an existing one. Redeclaring in the same scope is allowed. Undefined names are runtime errors (exit 70). Added syntax errors for missing `;` and `}` and for invalid assignment targets, with synchronization and exit 65 before anything runs. The REPL keeps variables across lines and recovers after runtime errors. `tests/lab0/hello.viper` is now a real program. |
| Lab 5 | Added `and` / `or` with short-circuiting that return the deciding operand, with `or` below `and` in precedence. `if`, `while` and `for` now execute; `for` is desugared into a block and a `while` loop. Added functions: `fn`, `return`, calls as a postfix operator, arity checking, lexical scope, and closures. Added native functions: `setup`, `render`, `turn`, `move`, `is_over`, `score`, `input`, `str`. Gave the language a purpose (a turn-based Snake game) with the game model in its own Go package. Reverted keyword spellings to `let`, `print`, `for`, `while`, `fn`, `return`, `null`. Null values now print as `null`. |
| Gameplay update | Renamed the Boolean game-status native to `is_over()`, restricted movement to valid WASD inputs, and added Go unit tests and Viper sidecar integration tests. |
