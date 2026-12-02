package evaluator

import (
	"bufio"
	"os"
)

// Interpreter holds the active environment and the game world the natives act on.
type Interpreter struct {
	env   *Environment
	world *World
}

// NewInterpreter creates the globals and registers every native before any user code runs.
// File mode and the REPL both call this, so they share one setup.
func NewInterpreter() *Interpreter {
	globals := NewEnvironment(nil)
	world := &World{}
	registerNatives(globals, world, bufio.NewReader(os.Stdin))

	return &Interpreter{
		env:   globals,
		world: world,
	}
}
