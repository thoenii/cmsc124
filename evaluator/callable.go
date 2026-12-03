package evaluator

// Callable is anything Viper code can call, user-defined or native.
// evaluateCall handles the not-callable and arity checks once, for both.
type Callable interface {
	Arity() int

	// Call runs the function. evaluateCall has already checked
	// len(args) == Arity(), so implementations may index args freely.
	Call(in *Interpreter, args []Value) (Value, error)
}
