package raster

import (
	"image"
	"image/color"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// Faker is a fake Screen that records the cells set on it.
type Faker struct {
	screen map[image.Point]uv.Cell
	width  int
	height int
}

func (f Faker) SetCell(x, y int, c *uv.Cell) {
	f.screen[image.Point{X: x, Y: y}] = *c
}

func (f Faker) CellAt(x, y int) uv.Cell {
	return f.screen[image.Point{X: x, Y: y}]
}

func (f Faker) Bounds() image.Rectangle {
	return image.Rectangle{
		Min: image.Point{X: 0, Y: 0},
		Max: image.Point{X: f.width, Y: f.height},
	}
}

func newFaker(width, height int) Faker {
	return Faker{
		screen: make(map[image.Point]uv.Cell),
		width:  width,
		height: height,
	}
}

const halfBlock = "▀"

func assertCell(t *testing.T, c uv.Cell, s uv.Style, content string, width int) {
	t.Helper()

	if c.Content != content {
		t.Errorf("Cell Content = %s, wanted %s", c.Content, content)
	}

	if c.Style.Fg != s.Fg {
		t.Errorf("Cell Fg = %v, wanted %v", c.Style.Fg, s.Fg)
	}

	if c.Style.Bg != s.Bg {
		t.Errorf("Cell Bg = %v, wanted %v", c.Style.Bg, s.Bg)
	}

	if c.Width != width {
		t.Errorf("Cell Width = %d, wanted %d", c.Width, width)
	}
}

func TestDrawOneByTwoPixels(t *testing.T) {
	faker := newFaker(10, 3)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 1, Y: 2},
		},
	)

	src.Set(0, 0, red)
	src.Set(0, 1, blue)

	Draw(faker, src, 0, 0)

	if len(faker.screen) != 1 {
		t.Errorf("Draw() = %d cells were set, wanted 1", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{Fg: red, Bg: blue}, halfBlock, 1)
	assertCell(t, faker.CellAt(1, 1), uv.Style{}, "", 0)
}

func TestDrawTwoByFourPixels(t *testing.T) {
	faker := newFaker(10, 3)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	green := color.NRGBA{R: 0, G: 255, B: 0, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 2, Y: 4},
		},
	)

	src.Set(0, 0, red)
	src.Set(0, 1, green)
	src.Set(1, 0, blue)
	src.Set(1, 1, white)
	src.Set(0, 2, green)
	src.Set(0, 3, red)
	src.Set(1, 2, white)
	src.Set(1, 3, blue)

	Draw(faker, src, 0, 0)

	if len(faker.screen) != 4 {
		t.Errorf("Draw() = %d cells were set, wanted 4", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{Fg: red, Bg: green}, halfBlock, 1)
	assertCell(t, faker.CellAt(1, 0), uv.Style{Fg: blue, Bg: white}, halfBlock, 1)
	assertCell(t, faker.CellAt(0, 1), uv.Style{Fg: green, Bg: red}, halfBlock, 1)
	assertCell(t, faker.CellAt(1, 1), uv.Style{Fg: white, Bg: blue}, halfBlock, 1)
	assertCell(t, faker.CellAt(2, 2), uv.Style{}, "", 0)
}

func TestDrawOneByThreePixels(t *testing.T) {
	faker := newFaker(10, 3)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 1, Y: 3},
		},
	)

	src.Set(0, 0, red)
	src.Set(0, 1, blue)
	src.Set(0, 2, white)

	Draw(faker, src, 0, 0)

	if len(faker.screen) != 2 {
		t.Errorf("Draw() = %d cells were set, wanted 2", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{Fg: red, Bg: blue}, halfBlock, 1)
	assertCell(t, faker.CellAt(0, 1), uv.Style{Fg: white}, halfBlock, 1)
	assertCell(t, faker.CellAt(1, 1), uv.Style{}, "", 0)
}

func TestDrawOffset(t *testing.T) {
	faker := newFaker(10, 3)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 1, Y: 2},
		},
	)

	src.Set(0, 0, red)
	src.Set(0, 1, blue)

	Draw(faker, src, 3, 1)

	if len(faker.screen) != 1 {
		t.Errorf("Draw() = %d cells were set, wanted 1", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{}, "", 0)
	assertCell(t, faker.CellAt(3, 1), uv.Style{Fg: red, Bg: blue}, halfBlock, 1)
}

func TestDrawNegativeOffset(t *testing.T) {
	faker := newFaker(10, 3)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 2, Y: 2},
		},
	)

	src.Set(0, 0, white)
	src.Set(1, 0, white)
	src.Set(0, 1, red)
	src.Set(1, 1, blue)

	Draw(faker, src, -1, 0)

	if len(faker.screen) != 1 {
		t.Errorf("Draw() = %d cells were set, wanted 1", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{Fg: white, Bg: blue}, halfBlock, 1)
	assertCell(t, faker.CellAt(1, 0), uv.Style{}, "", 0)
	assertCell(t, faker.CellAt(0, 1), uv.Style{}, "", 0)
}

func TestDrawLargerThanScreen(t *testing.T) {
	faker := newFaker(1, 1)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 4, Y: 4},
		},
	)

	// red square
	for x := range 4 {
		for y := range 4 {
			src.Set(x, y, red)
		}
	}

	// mark the first cell with a different color
	src.Set(0, 0, white)
	src.Set(0, 1, white)

	Draw(faker, src, 0, 0)

	if len(faker.screen) != 1 {
		t.Errorf("Draw() = %d cells were set, wanted 1", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{Fg: white, Bg: white}, halfBlock, 1)
	assertCell(t, faker.CellAt(0, 1), uv.Style{}, "", 0)
	assertCell(t, faker.CellAt(1, 1), uv.Style{}, "", 0)
}

func TestDrawIntoZeroSizeScreen(t *testing.T) {
	faker := newFaker(0, 0)

	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}

	src := image.NewNRGBA(
		image.Rectangle{
			Min: image.Point{X: 0, Y: 0},
			Max: image.Point{X: 1, Y: 1},
		},
	)

	src.Set(0, 0, red)
	Draw(faker, src, 0, 0)

	if len(faker.screen) != 0 {
		t.Errorf("Draw() = %d cells were set, wanted 0", len(faker.screen))
	}

	assertCell(t, faker.CellAt(0, 0), uv.Style{}, "", 0)
}
