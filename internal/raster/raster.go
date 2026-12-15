// Package raster turns pixels into half-block terminal cells.
package raster

import (
	"image"

	uv "github.com/charmbracelet/ultraviolet"
)

const block = "▀"

// Screen is where we draw the cells.
type Screen interface {
	SetCell(x, y int, c *uv.Cell)
	Bounds() image.Rectangle
}

// Draw puts the image pixels in terminal cells.
// Cells outside the dst bounds are skipped.
// offX and offY are the image offset in cells.
// The src must start at 0, 0.
// If the src height is odd, the last row of cells has no bg color.
func Draw(dst Screen, src *image.NRGBA, offX, offY int) {
	size := src.Bounds()
	out := dst.Bounds()

	for x := range size.Dx() {
		for y := 0; y < size.Dy(); y += 2 {
			point := image.Point{X: offX + x, Y: offY + (y / 2)}

			if point.In(out) {
				style := uv.Style{Fg: src.NRGBAAt(x, y)}
				if y+1 < size.Dy() {
					style.Bg = src.NRGBAAt(x, y+1)
				}

				dst.SetCell(
					point.X,
					point.Y,
					&uv.Cell{Content: block, Width: 1, Style: style},
				)
			}
		}
	}
}
