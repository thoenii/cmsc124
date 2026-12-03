// Package game is the model for Viper's Snake game: board, snake, apple, and
// the movement and collision rules. It knows nothing about the interpreter.
package game

import (
	"fmt"
	"math/rand"
)

// Point is a cell on the board. X grows rightward and Y grows downward.
type Point struct {
	X, Y int
}

// Game is the whole board state. Snake[0] is the head.
type Game struct {
	Width, Height int
	Snake         []Point
	Dir           Point
	Apple         Point
	Score         int
	Over          bool
	rng           *rand.Rand
}

// NewGame creates a board with a one-cell snake in the middle, heading right.
// The seed is stored in the game so apple placement can be repeated in tests.
func NewGame(w, h int, seed int64) *Game {
	source := rand.NewSource(seed)

	g := &Game{
		Width:  w,
		Height: h,
		Snake:  []Point{{w / 2, h / 2}},
		Dir:    Point{1, 0},
		rng:    rand.New(source),
	}
	g.placeApple()
	return g
}

// placeApple picks from the list of free cells instead of retrying randomly,
// so a nearly full grid cannot loop. A full grid ends the game as a win.
func (g *Game) placeApple() {
	var free []Point
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			p := Point{x, y}
			if !g.onSnake(p) {
				free = append(free, p)
			}
		}
	}

	if len(free) == 0 {
		g.Over = true
		return
	}
	g.Apple = free[g.rng.Intn(len(free))]
}

// onSnake reports whether any part of the snake is on p.
func (g *Game) onSnake(p Point) bool {
	for _, s := range g.Snake {
		if s == p {
			return true
		}
	}
	return false
}

// outOfBounds reports whether p is outside the board.
func (g *Game) outOfBounds(p Point) bool {
	return p.X < 0 || p.X >= g.Width || p.Y < 0 || p.Y >= g.Height
}

// hitsBody reports whether next lands on the snake's body.
// The tail cell is vacated this turn unless the snake is eating, so it is safe to enter.
func (g *Game) hitsBody(next Point, eating bool) bool {
	body := g.Snake
	if !eating {
		body = g.Snake[:len(g.Snake)-1]
	}

	for _, s := range body {
		if s == next {
			return true
		}
	}
	return false
}

// Move advances the snake one cell in its current direction.
// Hitting a wall or the body ends the game; reaching the apple grows the snake.
func (g *Game) Move() {
	if g.Over {
		return
	}

	head := g.Snake[0]
	next := Point{head.X + g.Dir.X, head.Y + g.Dir.Y}
	eating := next == g.Apple

	if g.outOfBounds(next) || g.hitsBody(next, eating) {
		g.Over = true
		return
	}

	g.Snake = append([]Point{next}, g.Snake...)
	if !eating {
		g.Snake = g.Snake[:len(g.Snake)-1]
		return
	}

	g.Score++
	// The new head is already in place, so the apple cannot spawn under it.
	g.placeApple()
}

// Turn sets the direction to "up", "down", "left" or "right".
// A reversal is ignored once the snake has a neck, since it would run the head into it.
func (g *Game) Turn(dir string) error {
	var d Point

	switch dir {
	case "up":
		d = Point{0, -1}
	case "down":
		d = Point{0, 1}
	case "left":
		d = Point{-1, 0}
	case "right":
		d = Point{1, 0}
	default:
		return fmt.Errorf("unknown direction %q (use up, down, left or right).", dir)
	}

	reversing := d.X == -g.Dir.X && d.Y == -g.Dir.Y
	if len(g.Snake) > 1 && reversing {
		return nil
	}
	g.Dir = d
	return nil
}
