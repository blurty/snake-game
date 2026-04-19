package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Direction represents movement direction
type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

// Point represents a coordinate on the game board
type Point struct {
	X, Y int
}

// Game holds the entire game state
type Game struct {
	screen    tcell.Screen
	snake     []Point
	food      Point
	dir       Direction
	score     int
	gameOver  bool
	paused    bool
	boardW    int
	boardH    int
	offsetX   int
	offsetY   int
	speed     time.Duration
	highScore int
}

func NewGame(screen tcell.Screen) *Game {
	w, h := screen.Size()

	boardW := 40
	boardH := 20
	if w-4 < boardW {
		boardW = w - 4
	}
	if h-6 < boardH {
		boardH = h - 6
	}

	offsetX := (w - boardW*2) / 2
	offsetY := (h - boardH) / 2

	g := &Game{
		screen:  screen,
		boardW:  boardW,
		boardH:  boardH,
		offsetX: offsetX,
		offsetY: offsetY,
		speed:   120 * time.Millisecond,
	}
	g.reset()
	return g
}

func (g *Game) reset() {
	cx, cy := g.boardW/2, g.boardH/2
	g.snake = []Point{
		{cx, cy},
		{cx - 1, cy},
		{cx - 2, cy},
	}
	g.dir = Right
	g.score = 0
	g.gameOver = false
	g.paused = false
	g.speed = 120 * time.Millisecond
	g.spawnFood()
}

func (g *Game) spawnFood() {
	for {
		g.food = Point{
			X: rand.Intn(g.boardW),
			Y: rand.Intn(g.boardH),
		}
		conflict := false
		for _, p := range g.snake {
			if p == g.food {
				conflict = true
				break
			}
		}
		if !conflict {
			return
		}
	}
}

func (g *Game) update() {
	if g.gameOver || g.paused {
		return
	}

	head := g.snake[0]
	var newHead Point

	switch g.dir {
	case Up:
		newHead = Point{head.X, head.Y - 1}
	case Down:
		newHead = Point{head.X, head.Y + 1}
	case Left:
		newHead = Point{head.X - 1, head.Y}
	case Right:
		newHead = Point{head.X + 1, head.Y}
	}

	// Check wall collision
	if newHead.X < 0 || newHead.X >= g.boardW || newHead.Y < 0 || newHead.Y >= g.boardH {
		g.gameOver = true
		if g.score > g.highScore {
			g.highScore = g.score
		}
		return
	}

	// Check self collision
	for _, p := range g.snake {
		if newHead == p {
			g.gameOver = true
			if g.score > g.highScore {
				g.highScore = g.score
			}
			return
		}
	}

	g.snake = append([]Point{newHead}, g.snake...)

	// Check food
	if newHead == g.food {
		g.score++
		g.spawnFood()
		// Speed up slightly every 5 points
		if g.score%5 == 0 && g.speed > 50*time.Millisecond {
			g.speed -= 10 * time.Millisecond
		}
	} else {
		g.snake = g.snake[:len(g.snake)-1]
	}
}

func (g *Game) draw() {
	g.screen.Clear()

	// Styles
	borderStyle := tcell.StyleDefault.Foreground(tcell.ColorDarkCyan)
	snakeHeadStyle := tcell.StyleDefault.Foreground(tcell.ColorGreen).Bold(true)
	snakeBodyStyle := tcell.StyleDefault.Foreground(tcell.ColorLime)
	foodStyle := tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)
	textStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)
	titleStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
	scoreStyle := tcell.StyleDefault.Foreground(tcell.ColorAqua)

	ox, oy := g.offsetX, g.offsetY

	// Draw border
	for x := 0; x <= g.boardW*2+1; x++ {
		g.screen.SetContent(ox+x, oy-1, '─', nil, borderStyle)
		g.screen.SetContent(ox+x, oy+g.boardH, '─', nil, borderStyle)
	}
	for y := 0; y < g.boardH; y++ {
		g.screen.SetContent(ox, oy+y, '│', nil, borderStyle)
		g.screen.SetContent(ox+g.boardW*2+1, oy+y, '│', nil, borderStyle)
	}
	g.screen.SetContent(ox, oy-1, '┌', nil, borderStyle)
	g.screen.SetContent(ox+g.boardW*2+1, oy-1, '┐', nil, borderStyle)
	g.screen.SetContent(ox, oy+g.boardH, '└', nil, borderStyle)
	g.screen.SetContent(ox+g.boardW*2+1, oy+g.boardH, '╘', nil, borderStyle)

	// Draw title
	title := " SNAKE GAME "
	titleX := ox + (g.boardW*2+2-len(title))/2
	drawString(g.screen, titleX, oy-2, titleStyle, title)

	// Draw snake
	for i, p := range g.snake {
		sx := ox + 1 + p.X*2
		sy := oy + p.Y
		if i == 0 {
			// Head with direction indicator
			var headChar rune
			switch g.dir {
			case Up:
				headChar = '▲'
			case Down:
				headChar = '▼'
			case Left:
				headChar = '◄'
			case Right:
				headChar = '►'
			}
			g.screen.SetContent(sx, sy, headChar, nil, snakeHeadStyle)
		} else {
			g.screen.SetContent(sx, sy, '●', nil, snakeBodyStyle)
		}
	}

	// Draw food
	fx := ox + 1 + g.food.X*2
	fy := oy + g.food.Y
	g.screen.SetContent(fx, fy, '★', nil, foodStyle)

	// Draw score panel
	infoY := oy + g.boardH + 1
	drawString(g.screen, ox+1, infoY, scoreStyle, fmt.Sprintf("Score: %d", g.score))
	drawString(g.screen, ox+20, infoY, scoreStyle, fmt.Sprintf("Best: %d", g.highScore))
	drawString(g.screen, ox+38, infoY, scoreStyle, fmt.Sprintf("Length: %d", len(g.snake)))

	// Draw controls help
	helpY := infoY + 1
	drawString(g.screen, ox+1, helpY, textStyle, "Arrow/WASD: Move  P: Pause  Q: Quit  R: Restart")

	// Draw paused overlay
	if g.paused {
		pauseStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
		msg := "|| PAUSED ||"
		px := ox + (g.boardW*2+2-len(msg))/2
		py := oy + g.boardH/2
		drawString(g.screen, px, py, pauseStyle, msg)
	}

	// Draw game over overlay
	if g.gameOver {
		g.drawGameOver()
	}

	g.screen.Show()
}

func (g *Game) drawGameOver() {
	ox, oy := g.offsetX, g.offsetY
	centerY := oy + g.boardH/2

	// Dim background
	dimStyle := tcell.StyleDefault.Foreground(tcell.ColorDarkGray)
	for y := 0; y < g.boardH; y++ {
		for x := 1; x <= g.boardW*2; x++ {
			g.screen.SetContent(ox+x, oy+y, '·', nil, dimStyle)
		}
	}

	boxStyle := tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)
	msgStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	scoreStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow)

	lines := []struct {
		text  string
		style tcell.Style
	}{
		{"╔══════════════════════╗", boxStyle},
		{"║     GAME  OVER!     ║", boxStyle},
		{fmt.Sprintf("║   Score: %-11d║", g.score), scoreStyle},
		{fmt.Sprintf("║   Best:  %-11d║", g.highScore), scoreStyle},
		{"║                      ║", boxStyle},
		{"║  R: Restart  Q: Quit ║", msgStyle},
		{"╚══════════════════════╝", boxStyle},
	}

	startY := centerY - len(lines)/2
	for i, line := range lines {
		lx := ox + (g.boardW*2+2-len(line.text)/1)/2 - 4
		drawString(g.screen, lx, startY+i, line.style, line.text)
	}
}

func drawString(screen tcell.Screen, x, y int, style tcell.Style, str string) {
	col := x
	for _, r := range str {
		screen.SetContent(col, y, r, nil, style)
		col++
	}
}

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}
	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}
	defer screen.Fini()

	screen.SetStyle(tcell.StyleDefault.Background(tcell.ColorBlack))
	screen.EnableMouse()
	screen.Clear()

	game := NewGame(screen)

	// Game loop
	ticker := time.NewTicker(game.speed)
	defer ticker.Stop()

	eventCh := make(chan tcell.Event)
	go func() {
		for {
			eventCh <- screen.PollEvent()
		}
	}()

	game.draw()

	for {
		select {
		case ev := <-eventCh:
			switch e := ev.(type) {
			case *tcell.EventKey:
				switch {
				case e.Key() == tcell.KeyEscape || e.Rune() == 'q' || e.Rune() == 'Q':
					return
				case e.Rune() == 'r' || e.Rune() == 'R':
					game.reset()
					ticker.Reset(game.speed)
				case e.Rune() == 'p' || e.Rune() == 'P':
					if !game.gameOver {
						game.paused = !game.paused
					}
				case (e.Key() == tcell.KeyUp || e.Rune() == 'w' || e.Rune() == 'W') && game.dir != Down:
					game.dir = Up
				case (e.Key() == tcell.KeyDown || e.Rune() == 's' || e.Rune() == 'S') && game.dir != Up:
					game.dir = Down
				case (e.Key() == tcell.KeyLeft || e.Rune() == 'a' || e.Rune() == 'A') && game.dir != Right:
					game.dir = Left
				case (e.Key() == tcell.KeyRight || e.Rune() == 'd' || e.Rune() == 'D') && game.dir != Left:
					game.dir = Right
				}
			case *tcell.EventResize:
				screen.Sync()
			}
			game.draw()

		case <-ticker.C:
			oldSpeed := game.speed
			game.update()
			game.draw()
			if game.speed != oldSpeed {
				ticker.Reset(game.speed)
			}
		}
	}
}
