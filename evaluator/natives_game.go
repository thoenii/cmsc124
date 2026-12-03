package evaluator

import (
	"errors"
	"fmt"
	"math"
	"time"

	"cmsc124/game"
)

const (
	minBoardSize = 3
	maxBoardSize = 50
)

// World holds the current game, which is nil until setup() is called.
// NewInterpreter creates one World and hands it to every native.
type World struct {
	G *game.Game
}

// errNoGame is the shared message for natives called before setup().
var errNoGame = errors.New("no game yet; call setup(w, h) first.")

// current returns the active game, or an error naming the native that needs one.
func (w *World) current(name string) (*game.Game, error) {
	if w.G == nil {
		return nil, fmt.Errorf("%s: %w", name, errNoGame)
	}
	return w.G, nil
}

// newGameNatives returns setup, render, turn, move, score and is_over, bound to w.
func newGameNatives(w *World) []*NativeFn {
	return []*NativeFn{
		NewNative("setup", 2, func(args []Value) (Value, error) {
			width, err := boardSize("setup", "w", args[0])
			if err != nil {
				return nil, err
			}
			height, err := boardSize("setup", "h", args[1])
			if err != nil {
				return nil, err
			}

			// Seeded by the clock, so apple placement differs every run.
			w.G = game.NewGame(width, height, time.Now().UnixNano())
			return nil, nil
		}),

		NewNative("render", 0, func(_ []Value) (Value, error) {
			g, err := w.current("render")
			if err != nil {
				return nil, err
			}
			fmt.Print(g.RenderArcade())
			return nil, nil
		}),

		NewNative("turn", 1, func(args []Value) (Value, error) {
			dir, ok := args[0].(string)
			if !ok {
				return nil, errors.New("turn: dir must be a string.")
			}
			g, err := w.current("turn")
			if err != nil {
				return nil, err
			}

			err = g.Turn(dir)
			if err != nil {
				return nil, fmt.Errorf("turn: %w", err)
			}
			return nil, nil
		}),

		NewNative("move", 0, func(_ []Value) (Value, error) {
			g, err := w.current("move")
			if err != nil {
				return nil, err
			}
			g.Move()
			return nil, nil
		}),

		NewNative("score", 0, func(_ []Value) (Value, error) {
			g, err := w.current("score")
			if err != nil {
				return nil, err
			}
			return float64(g.Score), nil
		}),

		NewNative("is_over", 0, func(_ []Value) (Value, error) {
			g, err := w.current("is_over")
			if err != nil {
				return nil, err
			}
			return g.Over, nil
		}),
	}
}

// boardSize checks that v is a whole number from minBoardSize to maxBoardSize.
func boardSize(fn, param string, v Value) (int, error) {
	n, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("%s: %s must be a number.", fn, param)
	}

	if n != math.Trunc(n) || n < minBoardSize || n > maxBoardSize {
		return 0, fmt.Errorf("%s: %s must be a whole number from %d to %d.",
			fn, param, minBoardSize, maxBoardSize)
	}
	return int(n), nil
}
