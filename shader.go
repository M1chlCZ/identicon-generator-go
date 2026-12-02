package identicon

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// DefaultShaderStrength is the intensity used when Config.ShaderStrength is
// zero.
const DefaultShaderStrength = 0.6

// Shader selects a deterministic finish pass for a rendered identicon.
type Shader uint8

const (
	// ShaderNone keeps the flat output unchanged. It is the zero value.
	ShaderNone Shader = iota
	// ShaderSoft adds a gentle bevel, an inner shadow and a small drop shadow.
	ShaderSoft
	// ShaderGloss adds a stronger bevel and a diagonal specular highlight.
	ShaderGloss
	// ShaderGlow adds a soft colored halo around the drawing.
	ShaderGlow
	// ShaderGrain adds deterministic fine grain.
	ShaderGrain
)

// String returns the CLI name of the shader.
func (s Shader) String() string {
	switch s {
	case ShaderNone:
		return "none"
	case ShaderSoft:
		return "soft"
	case ShaderGloss:
		return "gloss"
	case ShaderGlow:
		return "glow"
	case ShaderGrain:
		return "grain"
	default:
		return "unknown"
	}
}

// Shaders returns the built-in shader presets.
func Shaders() []Shader {
	return []Shader{ShaderNone, ShaderSoft, ShaderGloss, ShaderGlow, ShaderGrain}
}

// ParseShader converts a CLI name into a Shader.
func ParseShader(name string) (Shader, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "none":
		return ShaderNone, nil
	case "soft":
		return ShaderSoft, nil
	case "gloss", "glossy":
		return ShaderGloss, nil
	case "glow":
		return ShaderGlow, nil
	case "grain", "noise":
		return ShaderGrain, nil
	default:
		return ShaderNone, fmt.Errorf("unknown shader %q", name)
	}
}

func (config Config) shaderStrength() float64 {
	if math.IsNaN(config.ShaderStrength) || config.ShaderStrength <= 0 {
		return DefaultShaderStrength
	}
	return math.Min(1, config.ShaderStrength)
}

func applyShader(art *canvas, config Config, hash []byte) *canvas {
	if config.Shader == ShaderNone {
		return art
	}
	margin := shaderMargin(config)
	work := art
	if margin > 0 {
		work = expandCanvas(art, margin)
	}
	switch config.Shader {
	case ShaderSoft:
		softPass(work, config.shaderStrength())
	case ShaderGloss:
		softPass(work, config.shaderStrength()*0.9)
		glossPass(work, config)
	case ShaderGlow:
		glowPass(work, config, hash)
	case ShaderGrain:
		grainPass(work, config, hash)
	}
	if margin > 0 {
		work = cropCanvas(work, margin)
	}
	return work
}

func shaderMargin(config Config) int {
	size := min(config.Width, config.Height)
	limit := (size - 1) / 2
	if limit < 1 {
		return 0
	}
	var margin int
	switch config.Shader {
	case ShaderSoft, ShaderGloss:
		margin = max(1, size/100)
	case ShaderGlow:
		margin = max(2, min(16, size/32))
	default:
		return 0
	}
	return min(margin, limit)
}

func expandCanvas(source *canvas, margin int) *canvas {
	sourceWidth, sourceHeight := source.img.Rect.Dx(), source.img.Rect.Dy()
	expanded := newCanvas(sourceWidth+2*margin, sourceHeight+2*margin)
	offset := image.Pt(margin, margin)
	draw.Draw(expanded.img, source.img.Bounds().Add(offset), source.img, image.Point{}, draw.Src)
	expanded.copyMaskFrom(source, offset)
	return expanded
}

func cropCanvas(source *canvas, margin int) *canvas {
	width := source.img.Rect.Dx() - 2*margin
	height := source.img.Rect.Dy() - 2*margin
	cropped := newCanvas(width, height)
	draw.Draw(cropped.img, cropped.img.Bounds(), source.img, image.Pt(margin, margin), draw.Src)
	sourceStride := source.img.Rect.Dx()
	for y := 0; y < height; y++ {
		copy(
			cropped.mask[y*width:(y+1)*width],
			source.mask[(y+margin)*sourceStride+margin:(y+margin)*sourceStride+margin+width],
		)
	}
	return cropped
}

func softPass(art *canvas, strength float64) {
	width, height := art.img.Rect.Dx(), art.img.Rect.Dy()
	radius := max(1, min(width, height)/180)
	blurred := boxBlur(art.mask, width, height, radius)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			if art.mask[index] > 0 {
				light := (blurredAt(blurred, width, height, x-1, y) -
					blurredAt(blurred, width, height, x+1, y) +
					blurredAt(blurred, width, height, x, y-1) -
					blurredAt(blurred, width, height, x, y+1)) * 2.4
				factor := 1 + strength*light
				factor = clampFloat(factor, 0.55, 1.55)
				scalePixel(art.img, x, y, factor)
				continue
			}
			shadow := float64(maskAt(art.mask, width, height, x-2, y-2)) / 255
			if shadow > 0 {
				blendPixel(art.img, x, y, color.RGBA{A: 255}, shadow*strength*0.32)
			}
		}
	}
}

func glossPass(art *canvas, config Config) {
	width, height := art.img.Rect.Dx(), art.img.Rect.Dy()
	strength := config.shaderStrength()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if art.mask[y*width+x] == 0 {
				continue
			}
			position := (float64(x)/float64(width) + float64(y)/float64(height)) / 2
			band := math.Max(0, 1-math.Abs(position-0.32)*6)
			blendPixel(art.img, x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255}, band*strength*0.55)
		}
	}
}

func glowPass(art *canvas, config Config, hash []byte) {
	width, height := art.img.Rect.Dx(), art.img.Rect.Dy()
	radius := max(2, min(width, height)/32)
	blurred := boxBlur(art.mask, width, height, radius)
	colors := drawingColors(config, hash)
	glow := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	if len(colors) > 0 {
		r, g, b, _ := colors[0].RGBA()
		glow = color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255}
	}
	strength := config.shaderStrength()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			alpha := math.Pow(math.Max(0, blurred[index]), 1.2) * strength * 0.9
			if art.mask[index] > 0 {
				alpha *= 0.15
			}
			blendPixel(art.img, x, y, glow, alpha)
		}
	}
}

func grainPass(art *canvas, config Config, hash []byte) {
	width, height := art.img.Rect.Dx(), art.img.Rect.Dy()
	seed := binary.LittleEndian.Uint64(hash[:8])
	strength := config.shaderStrength()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if art.img.RGBAAt(x, y).A == 0 {
				continue
			}
			delta := float64(noiseAt(x, y, seed)) * strength * 0.6
			addPixel(art.img, x, y, delta)
		}
	}
}

func boxBlur(mask []uint8, width, height, radius int) []float64 {
	radius = max(1, radius)
	window := float64(2*radius + 1)
	horizontal := make([]float64, len(mask))
	for y := 0; y < height; y++ {
		sum := 0
		for offset := -radius; offset <= radius; offset++ {
			sum += int(mask[y*width+clampInt(offset, 0, width-1)])
		}
		for x := 0; x < width; x++ {
			value := float64(sum) / window / 255
			if value < 0 {
				value = 0
			}
			horizontal[y*width+x] = value
			sum -= int(mask[y*width+clampInt(x-radius, 0, width-1)])
			sum += int(mask[y*width+clampInt(x+radius+1, 0, width-1)])
		}
	}
	blurred := make([]float64, len(mask))
	for x := 0; x < width; x++ {
		sum := 0.0
		for offset := -radius; offset <= radius; offset++ {
			sum += horizontal[clampInt(offset, 0, height-1)*width+x]
		}
		for y := 0; y < height; y++ {
			value := sum / window
			if value < 0 {
				value = 0
			}
			blurred[y*width+x] = value
			sum -= horizontal[clampInt(y-radius, 0, height-1)*width+x]
			sum += horizontal[clampInt(y+radius+1, 0, height-1)*width+x]
		}
	}
	return blurred
}

func blurredAt(blurred []float64, width, height, x, y int) float64 {
	return blurred[clampInt(y, 0, height-1)*width+clampInt(x, 0, width-1)]
}

func maskAt(mask []uint8, width, height, x, y int) uint8 {
	return mask[clampInt(y, 0, height-1)*width+clampInt(x, 0, width-1)]
}

func scalePixel(img *image.RGBA, x, y int, factor float64) {
	pixel := img.RGBAAt(x, y)
	if pixel.A == 0 {
		return
	}
	img.SetRGBA(x, y, color.RGBA{
		R: clampByte(float64(pixel.R) * factor),
		G: clampByte(float64(pixel.G) * factor),
		B: clampByte(float64(pixel.B) * factor),
		A: pixel.A,
	})
}

func addPixel(img *image.RGBA, x, y int, delta float64) {
	pixel := img.RGBAAt(x, y)
	img.SetRGBA(x, y, color.RGBA{
		R: clampByte(float64(pixel.R) + delta),
		G: clampByte(float64(pixel.G) + delta),
		B: clampByte(float64(pixel.B) + delta),
		A: pixel.A,
	})
}

func blendPixel(img *image.RGBA, x, y int, source color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	alpha = clampFloat(alpha, 0, 1)
	if source.A != 255 {
		alpha *= float64(source.A) / 255
	}
	if alpha <= 0 {
		return
	}
	target := img.RGBAAt(x, y)
	targetAlpha := float64(target.A) / 255
	outAlpha := alpha + targetAlpha*(1-alpha)
	if outAlpha <= 0 {
		img.SetRGBA(x, y, color.RGBA{})
		return
	}
	channel := func(sourceChannel, targetChannel uint8) uint8 {
		value := (float64(sourceChannel)*alpha +
			float64(targetChannel)*targetAlpha*(1-alpha)) / outAlpha
		return clampByte(value)
	}
	img.SetRGBA(x, y, color.RGBA{
		R: channel(source.R, target.R),
		G: channel(source.G, target.G),
		B: channel(source.B, target.B),
		A: clampByte(outAlpha * 255),
	})
}

func noiseAt(x, y int, seed uint64) int {
	value := seed ^ uint64(x)*0x9e3779b97f4a7c15 ^ uint64(y)*0xc2b2ae3d27d4eb4f
	value ^= value >> 30
	value *= 0xbf58476d1ce4e5b9
	value ^= value >> 27
	value *= 0x94d049bb133111eb
	value ^= value >> 31
	return int(value%21) - 10
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampByte(value float64) uint8 {
	return uint8(clampFloat(math.Round(value), 0, 255))
}
