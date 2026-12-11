package pixie

import (
	"image/color"
	"testing"
)

func TestNewScreen(t *testing.T) {
	screen := NewScreen(20, 10)

	if screen.Width() != 20 {
		t.Errorf("Width() = %d; want 20", screen.Width())
	}

	if screen.Height() != 10 {
		t.Errorf("Height() = %d; want 10", screen.Height())
	}
}

func TestNewScreenWithNegativeX(t *testing.T) {
	screen := NewScreen(-1, 5)

	if screen.Width() != 0 {
		t.Errorf("Width() = %d; want 0", screen.Width())
	}
}

func TestNewScreenWithNegativeY(t *testing.T) {
	screen := NewScreen(1, -5)

	if screen.Height() != 0 {
		t.Errorf("Height() = %d; want 0", screen.Height())
	}
}

func TestClear(t *testing.T) {
	black := color.NRGBA{R: 0, G: 0, B: 0, A: 255}

	screen := NewScreen(20, 10)
	screen.Clear(black)

	if screen.Image().NRGBAAt(0, 0) != black {
		t.Errorf("pixel at top left corner was not cleared")
	}

	if screen.Image().NRGBAAt(19, 0) != black {
		t.Errorf("pixel at top right corner was not cleared")
	}

	if screen.Image().NRGBAAt(0, 9) != black {
		t.Errorf("pixel at bottom left corner was not cleared")
	}

	if screen.Image().NRGBAAt(19, 9) != black {
		t.Errorf("pixel at bottom right corner was not cleared")
	}
}

func TestSet(t *testing.T) {
	black := color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	screen := NewScreen(20, 10)
	screen.Set(5, 5, black)
	if c := screen.Image().NRGBAAt(5, 5); c != black {
		t.Errorf("Set() = %v; want black", c)
	}

	screen.Set(5, 5, white)
	if c := screen.Image().NRGBAAt(5, 5); c != white {
		t.Errorf("Set() = %v; want white", c)
	}
}

func TestSetOutside(t *testing.T) {
	black := color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	screen := NewScreen(20, 10)

	screen.Clear(white)
	screen.Set(-1, -1, black)

	if c := screen.Image().NRGBAAt(0, 0); c != white {
		t.Errorf("Set() = %v; want white", c)
	}

	screen.Set(20, 10, black)
	if c := screen.Image().NRGBAAt(19, 9); c != white {
		t.Errorf("Set() = %v; want white", c)
	}
}
