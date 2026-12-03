package game

import (
	"reflect"
	"testing"
)

// assertSnake fails the test unless the snake is exactly want, head first.
func assertSnake(t *testing.T, g *Game, want []Point) {
	t.Helper()
	if !reflect.DeepEqual(g.Snake, want) {
		t.Fatalf("snake = %v; want %v", g.Snake, want)
	}
}

// assertApple fails the test unless the apple is on the board and off the snake.
func assertApple(t *testing.T, g *Game) {
	t.Helper()
	p := g.Apple

	outsideX := p.X < 0 || p.X >= g.Width
	outsideY := p.Y < 0 || p.Y >= g.Height
	if outsideX || outsideY || g.onSnake(p) {
		t.Fatalf("invalid apple position: %v", p)
	}
}

// TestNewGame checks the starting snake, direction, score, and seeded apple.
func TestNewGame(t *testing.T) {
	g := NewGame(8, 6, 42)
	assertSnake(t, g, []Point{{4, 3}})

	if g.Width != 8 || g.Height != 6 {
		t.Fatalf("incorrect board size: %dx%d", g.Width, g.Height)
	}
	if g.Dir != (Point{1, 0}) {
		t.Fatalf("incorrect starting direction: %v", g.Dir)
	}
	if g.Score != 0 || g.Over {
		t.Fatalf("incorrect initial state: %+v", g)
	}

	assertApple(t, g)
	other := NewGame(8, 6, 42)
	if g.Apple != other.Apple {
		t.Fatal("same seed produced different apples")
	}
}

// TestNormalMove checks that moving without eating shifts the snake and nothing else.
func TestNormalMove(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Snake = []Point{{2, 2}, {1, 2}}
	g.Apple = Point{0, 0}

	g.Move()

	assertSnake(t, g, []Point{{3, 2}, {2, 2}})
	if g.Score != 0 || g.Over || g.Apple != (Point{0, 0}) {
		t.Fatal("normal move changed score, apple or game status")
	}
}

// TestTurn checks that each valid direction name sets the direction and the next move follows it.
func TestTurn(t *testing.T) {
	cases := []struct {
		name string
		dir  Point
	}{
		{"up", Point{0, -1}},
		{"down", Point{0, 1}},
		{"left", Point{-1, 0}},
		{"right", Point{1, 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame(5, 5, 42)
			g.Apple = Point{0, 0}

			err := g.Turn(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if g.Dir != tc.dir {
				t.Fatalf("direction = %v; want %v", g.Dir, tc.dir)
			}

			g.Move()
			assertSnake(t, g, []Point{{2 + tc.dir.X, 2 + tc.dir.Y}})
		})
	}
}

// TestInvalidTurn checks that an unknown direction is an error and changes nothing.
func TestInvalidTurn(t *testing.T) {
	g := NewGame(5, 5, 42)

	err := g.Turn("diagonal")
	if err == nil {
		t.Fatal("expected invalid direction error")
	}
	if g.Dir != (Point{1, 0}) {
		t.Fatal("invalid turn changed direction")
	}
}

// TestReverseIgnored checks that a 180-degree turn is silently ignored.
func TestReverseIgnored(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Snake = []Point{{2, 2}, {1, 2}}
	g.Apple = Point{0, 0}

	err := g.Turn("left")
	if err != nil {
		t.Fatal(err)
	}
	if g.Dir != (Point{1, 0}) {
		t.Fatal("reverse should be ignored")
	}

	g.Move()
	assertSnake(t, g, []Point{{3, 2}, {2, 2}})
}

// TestEatApple checks growth, scoring, and that a new apple appears after each meal.
func TestEatApple(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Apple = Point{3, 2}

	g.Move()
	assertSnake(t, g, []Point{{3, 2}, {2, 2}})
	if g.Score != 1 || g.Over {
		t.Fatal("expected score 1 and active game")
	}
	assertApple(t, g)

	g.Apple = Point{4, 2}
	g.Move()
	assertSnake(t, g, []Point{{4, 2}, {3, 2}, {2, 2}})
	if g.Score != 2 || g.Over {
		t.Fatal("expected score 2 and active game")
	}
	assertApple(t, g)
}

// TestWallCollision checks that hitting any wall ends the game without scoring.
func TestWallCollision(t *testing.T) {
	cases := []struct {
		name string
		head Point
		dir  Point
	}{
		{"right", Point{4, 2}, Point{1, 0}},
		{"left", Point{0, 2}, Point{-1, 0}},
		{"top", Point{2, 0}, Point{0, -1}},
		{"bottom", Point{2, 4}, Point{0, 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame(5, 5, 42)
			g.Snake = []Point{tc.head}
			g.Dir = tc.dir
			g.Apple = Point{0, 0}

			g.Move()

			if !g.Over || g.Score != 0 {
				t.Fatal("expected game over without scoring")
			}
			assertSnake(t, g, []Point{tc.head})
		})
	}
}

// TestSelfCollision checks that running into the body ends the game and leaves the snake as it was.
func TestSelfCollision(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Snake = []Point{{2, 2}, {2, 3}, {3, 3}, {3, 2}, {3, 1}}
	g.Dir = Point{1, 0}
	g.Apple = Point{0, 0}
	want := append([]Point(nil), g.Snake...)

	g.Move()

	if !g.Over || g.Score != 0 {
		t.Fatal("expected self-collision without scoring")
	}
	assertSnake(t, g, want)
}

// TestMoveIntoVacatedTail checks that stepping onto the cell the tail just left is legal.
func TestMoveIntoVacatedTail(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Snake = []Point{{2, 2}, {2, 3}, {3, 3}, {3, 2}}
	g.Dir = Point{1, 0}
	g.Apple = Point{0, 0}

	g.Move()

	if g.Over || g.Score != 0 {
		t.Fatal("moving into vacated tail should be legal")
	}
	assertSnake(t, g, []Point{{3, 2}, {2, 2}, {2, 3}, {3, 3}})
}

// TestFullBoard checks that filling the last free cell ends the game as a win.
func TestFullBoard(t *testing.T) {
	g := NewGame(2, 2, 42)
	g.Snake = []Point{{0, 0}, {0, 1}, {1, 1}}
	g.Dir = Point{1, 0}
	g.Apple = Point{1, 0}
	g.Score = 2

	g.Move()

	if !g.Over || g.Score != 3 || len(g.Snake) != 4 {
		t.Fatalf("expected full-board win: %+v", g)
	}
}

// TestMoveAfterGameOver checks that a finished game ignores further moves.
func TestMoveAfterGameOver(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Over = true
	g.Score = 2
	g.Apple = Point{3, 2}

	g.Move()

	assertSnake(t, g, []Point{{2, 2}})
	if g.Score != 2 || g.Apple != (Point{3, 2}) || !g.Over {
		t.Fatal("move changed finished game")
	}
}

// TestRender checks the board text, including that a finished game hides the apple.
func TestRender(t *testing.T) {
	g := NewGame(4, 3, 42)
	g.Snake = []Point{{2, 1}, {1, 1}}
	g.Apple = Point{3, 0}

	got := g.Render()
	want := "...*\n.oH.\n....\n"
	if got != want {
		t.Fatalf("render = %q; want %q", got, want)
	}

	g.Over = true
	got = g.Render()
	want = "....\n.oH.\n....\n"
	if got != want {
		t.Fatalf("finished render = %q; want %q", got, want)
	}
}
