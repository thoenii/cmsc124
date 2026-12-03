package evaluator

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

// registerNatives defines every built-in in the global environment.
func registerNatives(env *Environment, w *World, stdin *bufio.Reader) {
	natives := []*NativeFn{
		NewNative("str", 1, nativeStr),
		newInputNative(stdin),
	}
	natives = append(natives, newGameNatives(w)...)

	for _, n := range natives {
		env.Define(n.name, n)
	}
}

// nativeStr converts any value to a string using Stringify, the same formatting print uses.
// It exists because + never mixes types, so "Score: " + str(score()) needs it.
func nativeStr(args []Value) (Value, error) {
	return Stringify(args[0]), nil
}

// newInputNative returns a native that reads one line from stdin without its line ending.
// It returns nil at end of input, so piped programs cannot loop forever.
func newInputNative(stdin *bufio.Reader) *NativeFn {
	return NewNative("input", 0, func(_ []Value) (Value, error) {
		line, err := stdin.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if err != nil && line == "" {
			return nil, nil
		}
		return strings.TrimRight(line, "\r\n"), nil
	})
}
