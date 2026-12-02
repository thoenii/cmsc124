package main

import (
	"bufio"
	"cmsc124/evaluator"
	"cmsc124/parser"
	"cmsc124/scanner"
	"fmt"
	"os"
)

// main picks a mode from the command-line arguments.
// Anything that doesn't match a known shape prints the usage line and exits 64.
func main() {
	args := os.Args[1:]

	switch {
	case len(args) == 0:
		runRepl()
	case len(args) == 2 && args[0] == "--tokenize":
		runTokenizeFile(args[1])
	case len(args) == 2 && args[0] == "--parse":
		runParseFile(args[1])
	case len(args) == 2 && args[0] == "--eval":
		runEvalFile(args[1])
	case len(args) == 1:
		runProgramFile(args[0])
	default:
		fmt.Fprintln(os.Stderr, "Usage: ./run [--tokenize | --parse | --eval] <file>")
		os.Exit(64)
	}
}

// safely runs f and turns any Go panic into an ordinary error,
// so a host stack trace never reaches the user.
func safely(f func() error) (err error) {
	defer func() {
		r := recover()
		if r != nil {
			err = fmt.Errorf("Runtime error: internal error: %v", r)
		}
	}()
	return f()
}

// readSource reads a file's contents, exiting 64 if it can't be read.
func readSource(path string) string {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read file %q: %v\n", path, err)
		os.Exit(64)
	}
	return string(source)
}

// loadProgram reads, scans, and parses a file, exiting 64 or 65 on failure.
// Callers only ever receive a valid program, and nothing has run yet.
func loadProgram(path string) parser.Program {
	sc := scanner.NewScanner(readSource(path))
	tokens := sc.ScanTokens()
	if sc.HadError() {
		os.Exit(65)
	}

	prog, err := parser.NewParser(tokens).ParseProgram()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(65)
	}
	return prog
}

// execStmt runs one statement. An expression statement also prints its
// value, which is what --eval and the REPL show; everything else goes to Exec.
func execStmt(interp *evaluator.Interpreter, stmt parser.Stmt) error {
	switch s := stmt.(type) {
	case parser.ExprStmt:
		val, err := interp.Evaluate(s.Expression)
		if err != nil {
			return err
		}
		fmt.Println(evaluator.Stringify(val))
		return nil
	default:
		return interp.Exec(stmt)
	}
}

// runTokenizeFile scans a file and prints its token stream.
// It scans the whole file even after an error, then exits 65 if any occurred.
func runTokenizeFile(path string) {
	sc := scanner.NewScanner(readSource(path))
	tokens := sc.ScanTokens()

	// Printed inline because Token has no String() method.
	for _, tok := range tokens {
		var literal interface{} = "null"
		if tok.Literal != nil {
			literal = tok.Literal
		}
		fmt.Printf("Token(type=%s, lexeme=%s, literal=%v, line=%d)\n", tok.Type, tok.Lexeme, literal, tok.Line)
	}

	if sc.HadError() {
		os.Exit(65)
	}
	os.Exit(0)
}

// runParseFile parses a file and prints its tree, one line per top-level statement.
func runParseFile(path string) {
	prog := loadProgram(path)

	// An empty program prints nothing, not a blank line.
	out := parser.PrintProgram(prog)
	if out != "" {
		fmt.Println(out)
	}
	os.Exit(0)
}

// runEvalFile evaluates each statement and prints expression values (Lab 3 behavior).
// Exits 70 on the first runtime error.
func runEvalFile(path string) {
	prog := loadProgram(path)
	interpreter := evaluator.NewInterpreter()

	for _, stmt := range prog.Statements {
		err := safely(func() error {
			return execStmt(interpreter, stmt)
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(70)
		}
	}
	os.Exit(0)
}

// runProgramFile executes a program. Only print produces output.
// Exits 70 on the first runtime error; earlier output stays printed.
func runProgramFile(path string) {
	prog := loadProgram(path)
	interpreter := evaluator.NewInterpreter()

	for _, stmt := range prog.Statements {
		err := safely(func() error {
			return interpreter.Exec(stmt)
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(70)
		}
	}
	os.Exit(0)
}

// runRepl scans, parses, and runs one line at a time, reporting errors without ending the session.
// One interpreter is reused, so variables persist between lines.
func runRepl() {
	input := bufio.NewScanner(os.Stdin)
	interpreter := evaluator.NewInterpreter()

	for {
		fmt.Print("> ")
		if !input.Scan() {
			break
		}

		sc := scanner.NewScanner(input.Text())
		tokens := sc.ScanTokens()
		if sc.HadError() {
			continue
		}

		prog, err := parser.NewParser(tokens).ParseProgram()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		for _, stmt := range prog.Statements {
			err := safely(func() error {
				return execStmt(interpreter, stmt)
			})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				break
			}
		}
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "input error:", err)
	}
}
