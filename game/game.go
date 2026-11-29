// Package game is the model for Viper's Snake game: board, snake, apple, and
// the movement and collision rules.
package game

import (
	"math/rand"
	"fmt"
	"strings"
)

type Point struct {
	X, Y int
}

type Game struct {
	Width, Height int
	Snake         []Point // Snake[0] is the head
	Dir           Point
	Apple         Point
	Score         int
	Over          bool
	rng           *rand.Rand
}

func NewGame(w, h int, seed int64) *Game {
	source := rand.NewSource(seed) 	//stored in the game struct so that the apple can be seeded

	g := &Game{
		Width: w, Height: h,
		Snake: []Point{{w / 2, h / 2}},
		Dir:   Point{1, 0},
		rng:   rand.New(source),
	}
	g.placeApple()
	return g
}

// placeApple picks from the list of free cells instead of retrying randomly,
// so a nearly full grid cannot loop. A full grid ends the game (a win).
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
	count := len(free)        // how many free cells there are
	pick := g.rng.Intn(count) // a random number from 0 to count-1
	g.Apple = free[pick]      // the free cell at that index
}

func (g *Game) onSnake(p Point) bool {
	for _, s := range g.Snake {
		if s == p {
			return true
		}
	}
	return false
}

// Move advances the snake one cell in its current direction.
func (g *Game) Move() {
	if g.Over {
		return
	}

	head := g.Snake[0]
	next := Point{head.X + g.Dir.X, head.Y + g.Dir.Y}

	if next.X < 0 || next.X >= g.Width || next.Y < 0 || next.Y >= g.Height {
		g.Over = true
		return
	}

	eating := next == g.Apple

	// When not eating, the tail cell is vacated this turn, so moving into
	// it is legal. When eating, the tail stays, so the whole body counts.
	body := g.Snake
	if !eating {
		tail := len(g.Snake) - 1
		body = g.Snake[:tail] // everything except the tail
	}
	for _, s := range body {
		if s == next {
			g.Over = true
			return
		}
	}

	g.Snake = append([]Point{next}, g.Snake...)
	if eating {
		g.Score++
		g.placeApple() // after the new head is in, so the apple can't spawn under it
	} else {
		last := len(g.Snake) - 1
		g.Snake = g.Snake[:last] // drop the tail
	}
}

// Render returns the board as text, one row per line, ending in a newline.
// H is the head, o is the body, * is the apple, . is an empty cell.
func (g *Game) Render() string {
	var sb strings.Builder

	// Go through the board row by row (y), and within each row cell by cell (x)
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			p := Point{x, y}

			switch {
			case p == g.Snake[0]:	// head
				sb.WriteByte('H')
			case g.onSnake(p):		// body
				sb.WriteByte('o')
			case p == g.Apple && !g.Over:
				sb.WriteByte('*')	// apple ; hide if the game is over
			default:
				sb.WriteByte('.')	// empty cell
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (g *Game) RenderArcade() string {
    var sb strings.Builder

    // Terminal colors
    const green = "\033[92m"
    const body = "\033[32m"
    const red = "\033[91m"
    const gray = "\033[90m"
    const reset = "\033[0m"

    // Clear terminal
    sb.WriteString("\033[2J\033[H")

    // Game title
    sb.WriteString(green)
    sb.WriteString("╔════════════════════════════╗\n")
    sb.WriteString("║         V I P E R          ║\n")
    sb.WriteString("╚════════════════════════════╝\n")
    sb.WriteString(reset)

    // Score and snake length
    fmt.Fprintf(&sb, "\n SCORE: %03d    LENGTH: %d\n\n",
        g.Score, len(g.Snake))

    // Top border
    sb.WriteString(green + "┌")
    sb.WriteString(strings.Repeat("─", g.Width*2))
    sb.WriteString("┐" + reset + "\n")

    // Game board
    for y := 0; y < g.Height; y++ {
        sb.WriteString(green + "│" + reset)

        for x := 0; x < g.Width; x++ {
            p := Point{x, y}

            switch {
            case p == g.Snake[0]:
                sb.WriteString(green + "██" + reset)

            case g.onSnake(p):
                sb.WriteString(body + "▓▓" + reset)

            case p == g.Apple && !g.Over:
                sb.WriteString(red + "● " + reset)

            default:
                sb.WriteString(gray + "· " + reset)
            }
        }

        sb.WriteString(green + "│" + reset + "\n")
    }

    // Bottom border
    sb.WriteString(green + "└")
    sb.WriteString(strings.Repeat("─", g.Width*2))
    sb.WriteString("┘" + reset + "\n")

    // Game status
    if g.Over {
        sb.WriteString(red + "\n     GAME OVER!\n" + reset)
    } else {
        sb.WriteString(green + "\n     ● PLAYING\n" + reset)
    }

    return sb.String()
}

// Turn sets the direction to "up", "down", "left" or "right". 
// A turn that would reverse a snake longer than one cell is ignored, since it would
// run the head into the neck.
func (g *Game) Turn(dir string) error {
	var d Point

	// The screen's y axis points down, so "up" is y = -1 and "down" is y = +1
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
	// A one-cell snake has no neck, so it may turn around freely.
	// direction reverses when the new direction is the negative of the current direction
	if len(g.Snake) > 1 && d.X == -g.Dir.X && d.Y == -g.Dir.Y {
		return nil
	}
	g.Dir = d // for next move get direction
	return nil
}