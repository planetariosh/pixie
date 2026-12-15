package main

import (
	"image/color"
	"log"
	"time"

	uv "github.com/charmbracelet/ultraviolet"

	px "planetario.sh/pixie"
	"planetario.sh/pixie/internal/raster"
)

type State struct {
	x, y   int
	dx, dy int
	ready  bool
}

func main() {
	t := uv.DefaultTerminal()

	if err := run(t); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func draw(scr *uv.TerminalScreen, pixels *px.Screen, s State) {
	pixels.Clear(color.Black)

	pixels.Set(s.x, s.y, color.RGBA{R: 221, G: 120, B: 120, A: 255})
	raster.Draw(scr, pixels.Image(), 0, 0)

	scr.Render()
	scr.Flush()
}

func update(pixels *px.Screen, s *State) {
	if !s.ready {
		return
	}

	s.x += s.dx
	s.y += s.dy

	if s.x < 0 {
		s.x = pixels.Width() - 1
	}

	if s.x >= pixels.Width() {
		s.x = 0
	}

	if s.y < 0 {
		s.y = pixels.Height() - 1
	}

	if s.y >= pixels.Height() {
		s.y = 0
	}
}

func run(t *uv.Terminal) error {
	scr := t.Screen()
	scr.EnterAltScreen()

	pixels := px.NewScreen(0, 0)	

	if err := t.Start(); err != nil {
		return err
	}
	defer t.Stop()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	state := State{ready: false}

	for {
		select {
		case ev := <-t.Events():
			switch ev := ev.(type) {
			case uv.WindowSizeEvent:
				scr.Resize(ev.Width, ev.Height)
				pixels = px.NewScreen(ev.Width, ev.Height * 2)

				// compute initial state
				if !state.ready {
					state.dx = 1
					state.x = pixels.Width() / 2
					state.y = pixels.Height() / 2
					state.ready = true
				}

				draw(scr, pixels, state)
			case uv.KeyPressEvent:
				switch ev.String() {
				case "left":
					state.dx = -1
					state.dy = 0
				case "right":
					state.dx = 1
					state.dy = 0
				case "up":
					state.dx = 0
					state.dy = -1
				case "down":
					state.dx = 0
					state.dy = 1
				case "q", "ctrl+c":
					return nil
				}
			}
		case <-ticker.C:
			update(pixels, &state)
			draw(scr, pixels, state)
		}
	}
}
