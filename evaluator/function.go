package evaluator

import (
	"cmsc124/parser"
	"errors"
)

// ReturnSignal carries a return value up through Exec's error returns.
// It is not a real error, and only UserFunction.Call catches it.
type ReturnSignal struct {
	Value Value
}

// Error is only seen if a return escapes every function call.
func (ReturnSignal) Error() string {
	return "return outside function"
}

// UserFunction pairs a declaration with the environment it was declared in.
type UserFunction struct {
	Decl    parser.FunStmt
	Closure *Environment
}

// Arity is the number of declared parameters.
func (f *UserFunction) Arity() int {
	return len(f.Decl.Params)
}

// Call runs the body in a fresh environment enclosed by the closure, not the call site.
// One environment per call keeps recursive calls from sharing parameters.
func (f *UserFunction) Call(in *Interpreter, args []Value) (Value, error) {
	env := NewEnvironment(f.Closure)
	for i, p := range f.Decl.Params {
		env.Define(p.Lexeme, args[i])
	}

	err := in.executeBlock(f.Decl.Body, env)

	var ret ReturnSignal
	if errors.As(err, &ret) {
		return ret.Value, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, nil // fell off the end
}

// String is how a function value prints.
func (f *UserFunction) String() string {
	return "<fn " + f.Decl.Name.Lexeme + ">"
}
