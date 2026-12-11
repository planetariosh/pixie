package main

import (
	"image/color"
	"log"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"
	"github.com/charmbracelet/x/ansi"
)

type State struct {
	x, y  int
	ready bool
}

func newCell(s string) *uv.Cell {
	style := uv.Style{
		Fg: color.RGBA{R: 160, G: 32, B: 240, A: 255},
		Bg: ansi.White,
	}

	return &uv.Cell{Content: s, Width: 1, Style: style}
}

func main() {
	t := uv.DefaultTerminal()

	if err := run(t); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func draw(scr *uv.TerminalScreen, p *uv.Cell, s State) {
	screen.Clear(scr)
	scr.SetCell(s.x, s.y, p)

	scr.Render()
	scr.Flush()
}

func update(scr *uv.TerminalScreen, s *State) {
	bounds := scr.Bounds()

	// move x
	s.x += 1

	if s.x >= bounds.Dx() {
		s.x = 0
	}

	// in case we fall out of screen
	if s.y >= bounds.Dy() {
		s.y = 0
	}
}

func run(t *uv.Terminal) error {
	scr := t.Screen()
	scr.EnterAltScreen()

	if err := t.Start(); err != nil {
		return err
	}
	defer t.Stop()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	cell := newCell("▀")
	cellState := State{ready: false}

	for {
		select {
		case ev := <-t.Events():
			switch ev := ev.(type) {
			case uv.WindowSizeEvent:
				scr.Resize(ev.Width, ev.Height)

				// compute initial state
				if !cellState.ready {
					bounds := scr.Bounds()
					cellState.x = bounds.Dx() / 2
					cellState.y = bounds.Dy() / 2
					cellState.ready = true
				}

				draw(scr, cell, cellState)
			case uv.KeyPressEvent:
				if ev.MatchString("q") || ev.MatchString("ctrl+c") {
					return nil
				}
			}
		case <-ticker.C:
			update(scr, &cellState)
			draw(scr, cell, cellState)
		}
	}
}
