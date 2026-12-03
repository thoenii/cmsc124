package evaluator

import "fmt"

// NativeFn is a built-in function, always used by pointer.
// A struct holding a func field is not comparable, so == on a value copy would panic.
type NativeFn struct {
	name  string
	arity int
	fn    func(args []Value) (Value, error)
}

// NewNative wraps a Go function as a Viper callable.
// Natives return plain errors, and evaluateCall adds the line number.
func NewNative(name string, arity int, fn func(args []Value) (Value, error)) *NativeFn {
	return &NativeFn{name: name, arity: arity, fn: fn}
}

// Arity is the number of arguments the native expects.
func (n *NativeFn) Arity() int {
	return n.arity
}

// Call ignores the interpreter; natives that need shared state capture it in their closure.
func (n *NativeFn) Call(_ *Interpreter, args []Value) (Value, error) {
	return n.fn(args)
}

// String is how a native function value prints.
func (n *NativeFn) String() string {
	return fmt.Sprintf("<native fn %s>", n.name)
}
