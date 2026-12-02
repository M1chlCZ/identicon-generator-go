package identicon

import (
	"image"
	"image/color"
	"image/draw"
)

// canvas pairs the rendered pixels with a coverage mask. The mask marks every
// pixel that belongs to the drawing, without the background, so a shader can
// build bevels, shadows and glows from the shape instead of guessing it from
// the colors.
type canvas struct {
	img  *image.RGBA
	mask []uint8
}

func newCanvas(width, height int) *canvas {
	return &canvas{
		img:  image.NewRGBA(image.Rect(0, 0, width, height)),
		mask: make([]uint8, width*height),
	}
}

func (c *canvas) bounds() image.Rectangle {
	return c.img.Bounds()
}

func (c *canvas) set(x, y int, value color.Color) {
	if !image.Pt(x, y).In(c.img.Bounds()) {
		return
	}
	c.img.Set(x, y, value)
	c.mask[y*c.img.Rect.Dx()+x] = 255
}

func (c *canvas) rect(x, y, width, height int, value color.Color) {
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			c.set(x+dx, y+dy, value)
		}
	}
}

func (c *canvas) fillBackground(value color.Color) {
	draw.Draw(c.img, c.img.Bounds(), image.NewUniform(value), image.Point{}, draw.Src)
}

func (c *canvas) copyMaskFrom(source *canvas, offset image.Point) {
	width, height := source.img.Rect.Dx(), source.img.Rect.Dy()
	stride := c.img.Rect.Dx()
	for y := 0; y < height; y++ {
		start := y * source.img.Rect.Dx()
		copy(
			c.mask[(y+offset.Y)*stride+offset.X:(y+offset.Y)*stride+offset.X+width],
			source.mask[start:start+width],
		)
	}
}
