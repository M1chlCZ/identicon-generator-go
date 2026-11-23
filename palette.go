package identicon

import (
	"fmt"
	"image/color"
	"strings"
)

// Palette selects the colors used to draw an identicon.
type Palette uint8

const (
	// PaletteHash derives the colors from the seed hash.
	PaletteHash Palette = iota
	// PaletteOcean uses deep blue and teal tones.
	PaletteOcean
	// PaletteForest uses green tones.
	PaletteForest
	// PaletteSunset uses warm orange and red tones.
	PaletteSunset
	// PaletteMono uses neutral grey tones.
	PaletteMono
)

// String returns the CLI name of the palette.
func (p Palette) String() string {
	switch p {
	case PaletteHash:
		return "hash"
	case PaletteOcean:
		return "ocean"
	case PaletteForest:
		return "forest"
	case PaletteSunset:
		return "sunset"
	case PaletteMono:
		return "mono"
	default:
		return "unknown"
	}
}

// ParsePalette converts a CLI name into a Palette.
func ParsePalette(name string) (Palette, error) {
	switch strings.ToLower(name) {
	case "hash":
		return PaletteHash, nil
	case "ocean":
		return PaletteOcean, nil
	case "forest":
		return PaletteForest, nil
	case "sunset":
		return PaletteSunset, nil
	case "mono":
		return PaletteMono, nil
	default:
		return 0, fmt.Errorf("unknown palette %q", name)
	}
}

var presetPalettes = map[Palette][]color.RGBA{
	PaletteOcean: {
		{R: 11, G: 60, B: 93, A: 255},
		{R: 29, G: 120, B: 116, A: 255},
		{R: 103, G: 146, B: 137, A: 255},
	},
	PaletteForest: {
		{R: 27, G: 67, B: 50, A: 255},
		{R: 45, G: 106, B: 79, A: 255},
		{R: 116, G: 198, B: 157, A: 255},
	},
	PaletteSunset: {
		{R: 127, G: 42, B: 42, A: 255},
		{R: 217, G: 93, B: 57, A: 255},
		{R: 240, G: 162, B: 2, A: 255},
	},
	PaletteMono: {
		{R: 17, G: 17, B: 17, A: 255},
		{R: 85, G: 85, B: 85, A: 255},
		{R: 153, G: 153, B: 153, A: 255},
	},
}

func paletteColors(palette Palette, hash []byte, grayscale bool) []color.Color {
	preset, ok := presetPalettes[palette]
	if !ok {
		return readablePalette(hash, grayscale)
	}
	colors := make([]color.Color, 0, len(preset))
	for _, value := range preset {
		if grayscale {
			colors = append(colors, color.Gray{Y: luminance(value)})
			continue
		}
		colors = append(colors, value)
	}
	return colors
}

func luminance(value color.RGBA) uint8 {
	l := (299*int(value.R) + 587*int(value.G) + 114*int(value.B)) / 1000
	return uint8(l)
}
