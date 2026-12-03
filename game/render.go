package game

import (
	"fmt"
	"strings"
)

// Terminal codes used by RenderArcade.
const (
	clearScreen = "\033[2J\033[H"
	green       = "\033[92m"
	darkGreen   = "\033[32m"
	red         = "\033[91m"
	gray        = "\033[90m"
	reset       = "\033[0m"
)

// arcadeTitle is the banner drawn above the board.
const arcadeTitle = green +
	"╔════════════════════════════╗\n" +
	"║         V I P E R          ║\n" +
	"╚════════════════════════════╝\n" +
	reset

// Render returns the board as plain text, one row per line, ending in a newline.
// H is the head, o is the body, * is the apple (hidden once over), . is empty.
func (g *Game) Render() string {
	var sb strings.Builder

	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			p := Point{x, y}

			switch {
			case p == g.Snake[0]:
				sb.WriteByte('H')
			case g.onSnake(p):
				sb.WriteByte('o')
			case p == g.Apple && !g.Over:
				sb.WriteByte('*')
			default:
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// RenderArcade returns a colored, framed board with a score line and status.
// It clears the terminal first, so use Render for anything that gets compared to text.
func (g *Game) RenderArcade() string {
	var sb strings.Builder

	sb.WriteString(clearScreen)
	sb.WriteString(arcadeTitle)
	fmt.Fprintf(&sb, "\n SCORE: %03d    LENGTH: %d\n\n", g.Score, len(g.Snake))

	sb.WriteString(g.arcadeBorder("┌", "┐"))
	for y := 0; y < g.Height; y++ {
		sb.WriteString(green + "│" + reset)
		for x := 0; x < g.Width; x++ {
			sb.WriteString(g.arcadeCell(Point{x, y}))
		}
		sb.WriteString(green + "│" + reset + "\n")
	}
	sb.WriteString(g.arcadeBorder("└", "┘"))

	sb.WriteString(g.arcadeStatus())
	return sb.String()
}

// arcadeBorder draws a horizontal edge as wide as the board, two characters per cell.
func (g *Game) arcadeBorder(left, right string) string {
	line := strings.Repeat("─", g.Width*2)
	return green + left + line + right + reset + "\n"
}

// arcadeCell returns the two-character colored tile for p.
func (g *Game) arcadeCell(p Point) string {
	switch {
	case p == g.Snake[0]:
		return green + "██" + reset
	case g.onSnake(p):
		return darkGreen + "▓▓" + reset
	case p == g.Apple && !g.Over:
		return red + "● " + reset
	default:
		return gray + "· " + reset
	}
}

// arcadeStatus returns the line under the board.
func (g *Game) arcadeStatus() string {
	if g.Over {
		return red + "\n     GAME OVER!\n" + reset
	}
	return green + "\n     ● PLAYING\n" + reset
}
