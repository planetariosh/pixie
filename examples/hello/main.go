package main

import (
	"image/color"
	"log"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"
	"github.com/charmbracelet/x/ansi"
)

func main() {
	t := uv.DefaultTerminal()

	if err := run(t); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func display(scr *uv.TerminalScreen, p *uv.Cell) {
	screen.Clear(scr)
	bounds := scr.Bounds()

	x := bounds.Dx() / 2
	y := bounds.Dy() / 2
	scr.SetCell(x, y, p)

	scr.Render()
	scr.Flush()
}

func newPixel(s string) *uv.Cell {
	style := uv.Style{
		Fg: color.RGBA{R: 160, G: 32, B: 240, A: 255},
		Bg: ansi.White,
	}

	return &uv.Cell{Content: s, Width: 1, Style: style}
}

func run(t *uv.Terminal) error {
	scr := t.Screen()
	scr.EnterAltScreen()

	if err := t.Start(); err != nil {
		return err
	}

	defer t.Stop()

	pixel := newPixel("▀")
	display(scr, pixel)

	for ev := range t.Events() {
		switch ev := ev.(type) {
		case uv.WindowSizeEvent:
			scr.Resize(ev.Width, ev.Height)
			display(scr, pixel)
		case uv.KeyPressEvent:
			if ev.MatchString("q") || ev.MatchString("ctrl+c") {
				return nil
			}
		}
	}

	return nil
}
