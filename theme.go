package identicon

import (
	"fmt"
	"image/color"
	"strings"
)

// Theme bundles a palette, shader and surface into one preset.
type Theme struct {
	// Name is the CLI name of the theme.
	Name string
	// Description is a short human-readable summary.
	Description string
	// Palette is the drawing palette.
	Palette Palette
	// Shader is the finish pass.
	Shader Shader
	// ShaderStrength is the finish intensity; zero uses the shader default.
	ShaderStrength float64
	// Padding is the margin around the drawing in pixels.
	Padding int
	// Transparent removes the background when true.
	Transparent bool
	// Background fills the canvas when its alpha is non-zero.
	Background color.RGBA
}

// Apply copies the theme values into a configuration. The caller can then
// override individual fields.
func (theme Theme) Apply(config Config) Config {
	config.Palette = theme.Palette
	config.Shader = theme.Shader
	config.ShaderStrength = theme.ShaderStrength
	config.Padding = theme.Padding
	config.Transparent = theme.Transparent
	if theme.Background.A > 0 {
		config.Background = theme.Background
	} else {
		config.Background = nil
	}
	return config
}

// Themes returns the built-in theme presets.
func Themes() []Theme {
	return []Theme{
		{
			Name:        "flat",
			Description: "current flat output with seed-derived colors",
			Palette:     PaletteHash,
			Shader:      ShaderNone,
		},
		{
			Name:           "studio",
			Description:    "warm surface with a gentle bevel",
			Palette:        PaletteOcean,
			Shader:         ShaderSoft,
			ShaderStrength: 0.65,
			Padding:        24,
			Background:     color.RGBA{R: 247, G: 242, B: 232, A: 255},
		},
		{
			Name:           "glass",
			Description:    "transparent glossy tile",
			Palette:        PaletteOcean,
			Shader:         ShaderGloss,
			ShaderStrength: 0.7,
			Padding:        28,
			Transparent:    true,
		},
		{
			Name:           "paper",
			Description:    "monochrome print with fine grain",
			Palette:        PaletteMono,
			Shader:         ShaderGrain,
			ShaderStrength: 0.35,
			Padding:        24,
			Background:     color.RGBA{R: 245, G: 240, B: 230, A: 255},
		},
		{
			Name:           "neon",
			Description:    "dark surface with a colored halo",
			Palette:        PaletteSunset,
			Shader:         ShaderGlow,
			ShaderStrength: 0.8,
			Padding:        20,
			Background:     color.RGBA{R: 16, G: 16, B: 20, A: 255},
		},
	}
}

// ParseTheme converts a CLI name into a theme.
func ParseTheme(name string) (Theme, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	for _, theme := range Themes() {
		if theme.Name == normalized {
			return theme, nil
		}
	}
	return Theme{}, fmt.Errorf("unknown theme %q", name)
}
