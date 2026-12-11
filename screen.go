// Package pixie is a 2D game engine that draws half-block pixels
// in the terminal.
package pixie

import (
	"image"
	"image/color"
)

// Screen is a pixel buffer, games draw into it.
// Coordinates are pixels, (0, 0) is the top left corner.
type Screen struct {
	image *image.NRGBA
}

// NewScreen returns a new screen of w by h pixels, initially transparent.
// Negative sizes are converted to 0.
func NewScreen(w, h int) *Screen {
	if w < 0 {
		w = 0
	}

	if h < 0 {
		h = 0
	}

	return &Screen{
		image: image.NewNRGBA(
			image.Rectangle{
				Min: image.Point{X: 0, Y: 0},
				Max: image.Point{X: w, Y: h},
			},
		),
	}
}

// Width returns the width in pixels.
func (s *Screen) Width() int {
	return s.image.Rect.Dx()
}

// Height returns the height in pixels.
func (s *Screen) Height() int {
	return s.image.Rect.Dy()
}

// Clear sets every pixel to c.
func (s *Screen) Clear(c color.Color) {
	nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)

	for y := range s.Height() {
		for x := range s.Width() {
			s.image.SetNRGBA(x, y, nrgba)
		}
	}
}

// Set paints the pixel at x, y to c.
// Positions outside the screen are ignored.
func (s *Screen) Set(x, y int, c color.Color) {
	s.image.Set(x, y, c)
}

// Image returns the underlying buffer, which shares pixels with the screen.
// Don't change it, the engine reads it to draw.
func (s *Screen) Image() *image.NRGBA {
	return s.image
}
