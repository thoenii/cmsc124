package game

import (
	"reflect"
	"testing"
)

func assertSnake(t *testing.T, g *Game, want []Point) {
	t.Helper()
	if !reflect.DeepEqual(g.Snake, want) {
		t.Fatalf("snake = %v; want %v", g.Snake, want)
	}
}

func TestNewGame(t *testing.T) {
	g := NewGame(8, 6, 42)
	assertSnake(t, g, []Point{{4, 3}})
	if g.Width != 8 || g.Height != 6 || g.Dir != (Point{1, 0}) || g.Score != 0 || g.Over {
		t.Fatalf("incorrect initial state: %+v", g)
	}
	assertApple(t, g)
	if g.Apple != NewGame(8, 6, 42).Apple {
		t.Fatal("same seed produced different apples")
	}
}

func assertApple(t *testing.T, g *Game) {
	t.Helper()
	p := g.Apple
	if p.X < 0 || p.X >= g.Width || p.Y < 0 || p.Y >= g.Height || g.onSnake(p) {
		t.Fatalf("invalid apple position: %v", p)
	}
}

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

func TestTurn(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  Point
	}{{"up", Point{0, -1}}, {"down", Point{0, 1}}, {"left", Point{-1, 0}}, {"right", Point{1, 0}}} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame(5, 5, 42)
			g.Apple = Point{0, 0}
			if err := g.Turn(tc.name); err != nil {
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

func TestInvalidTurn(t *testing.T) {
	g := NewGame(5, 5, 42)
	if err := g.Turn("diagonal"); err == nil {
		t.Fatal("expected invalid direction error")
	}
	if g.Dir != (Point{1, 0}) {
		t.Fatal("invalid turn changed direction")
	}
}

func TestReverseIgnored(t *testing.T) {
	g := NewGame(5, 5, 42)
	g.Snake = []Point{{2, 2}, {1, 2}}
	g.Apple = Point{0, 0}
	if err := g.Turn("left"); err != nil {
		t.Fatal(err)
	}
	if g.Dir != (Point{1, 0}) {
		t.Fatal("reverse should be ignored")
	}
	g.Move()
	assertSnake(t, g, []Point{{3, 2}, {2, 2}})
}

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

func TestWallCollision(t *testing.T) {
	for _, tc := range []struct {
		name      string
		head, dir Point
	}{{"right", Point{4, 2}, Point{1, 0}}, {"left", Point{0, 2}, Point{-1, 0}}, {"top", Point{2, 0}, Point{0, -1}}, {"bottom", Point{2, 4}, Point{0, 1}}} {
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

func TestRender(t *testing.T) {
	g := NewGame(4, 3, 42)
	g.Snake = []Point{{2, 1}, {1, 1}}
	g.Apple = Point{3, 0}
	if got, want := g.Render(), "...*\n.oH.\n....\n"; got != want {
		t.Fatalf("render = %q; want %q", got, want)
	}
	g.Over = true
	if got, want := g.Render(), "....\n.oH.\n....\n"; got != want {
		t.Fatalf("finished render = %q; want %q", got, want)
	}
}
