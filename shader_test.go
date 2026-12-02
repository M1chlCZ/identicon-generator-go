package identicon

import (
	"bytes"
	"image"
	"math"
	"testing"
)

func TestParseShader(t *testing.T) {
	t.Parallel()
	cases := map[string]Shader{
		"":       ShaderNone,
		"none":   ShaderNone,
		"soft":   ShaderSoft,
		"gloss":  ShaderGloss,
		"glossy": ShaderGloss,
		"glow":   ShaderGlow,
		"grain":  ShaderGrain,
		"noise":  ShaderGrain,
		" SOFT ": ShaderSoft,
	}
	for name, want := range cases {
		got, err := ParseShader(name)
		if err != nil || got != want {
			t.Fatalf("ParseShader(%q) = %v, %v; want %v", name, got, err, want)
		}
	}
	if _, err := ParseShader("chrome"); err == nil {
		t.Fatal("ParseShader accepted an unknown shader")
	}
}

func TestShaderNames(t *testing.T) {
	t.Parallel()
	for _, shader := range Shaders() {
		if shader.String() == "unknown" {
			t.Fatalf("shader %d has no name", shader)
		}
	}
}

func TestShaderChangesPixelsDeterministically(t *testing.T) {
	t.Parallel()
	base := DefaultConfig()
	base.Width = 64
	base.Height = 64
	base.GridSize = 5
	plain, err := Render("shader-seed", base)
	if err != nil {
		t.Fatal(err)
	}
	plainPixels := append([]byte(nil), plain.(*image.RGBA).Pix...)
	for _, shader := range []Shader{ShaderSoft, ShaderGloss, ShaderGlow, ShaderGrain} {
		config := base
		config.Shader = shader
		first, err := Render("shader-seed", config)
		if err != nil {
			t.Fatalf("%s: %v", shader, err)
		}
		second, err := Render("shader-seed", config)
		if err != nil {
			t.Fatalf("%s: %v", shader, err)
		}
		if !bytes.Equal(first.(*image.RGBA).Pix, second.(*image.RGBA).Pix) {
			t.Fatalf("%s output is not deterministic", shader)
		}
		if bytes.Equal(first.(*image.RGBA).Pix, plainPixels) {
			t.Fatalf("%s did not change the output", shader)
		}
		if first.Bounds() != plain.Bounds() {
			t.Fatalf("%s bounds = %v, want %v", shader, first.Bounds(), plain.Bounds())
		}
	}
}

func TestGlowKeepsAnOpaqueBackground(t *testing.T) {
	t.Parallel()
	theme, err := ParseTheme("neon")
	if err != nil {
		t.Fatal(err)
	}
	config := theme.Apply(DefaultConfig())
	config.Width = 120
	config.Height = 120
	img, err := Render("glow-opaque", config)
	if err != nil {
		t.Fatal(err)
	}
	rgba := img.(*image.RGBA)
	for y := 0; y < config.Height; y++ {
		for x := 0; x < config.Width; x++ {
			if rgba.RGBAAt(x, y).A != 255 {
				t.Fatalf("pixel %d,%d alpha = %d", x, y, rgba.RGBAAt(x, y).A)
			}
		}
	}
}

func TestShaderKeepsTransparentBackground(t *testing.T) {
	t.Parallel()
	config := DefaultConfig()
	config.Width = 48
	config.Height = 48
	config.Padding = 4
	config.Transparent = true
	for _, shader := range []Shader{ShaderSoft, ShaderGloss, ShaderGlow, ShaderGrain} {
		config.Shader = shader
		img, err := Render("transparent", config)
		if err != nil {
			t.Fatalf("%s: %v", shader, err)
		}
		rgba := img.(*image.RGBA)
		if got := rgba.RGBAAt(0, 0).A; got != 0 {
			t.Fatalf("%s corner alpha = %d, want 0", shader, got)
		}
	}
}

func TestShaderNoneMatchesDefaultOutput(t *testing.T) {
	t.Parallel()
	plain, err := Render("none-seed", DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	explicit := DefaultConfig()
	explicit.Shader = ShaderNone
	same, err := Render("none-seed", explicit)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plain.(*image.RGBA).Pix, same.(*image.RGBA).Pix) {
		t.Fatal("ShaderNone changed the default output")
	}
}

func TestShaderHandlesTinyImages(t *testing.T) {
	t.Parallel()
	for size := 1; size <= 5; size++ {
		for _, shader := range []Shader{ShaderSoft, ShaderGloss, ShaderGlow, ShaderGrain} {
			config := Config{Width: size, Height: size, GridSize: 1, Shader: shader}
			img, err := Render("tiny", config)
			if err != nil {
				t.Fatalf("%dx%d %s: %v", size, size, shader, err)
			}
			if img.Bounds().Dx() != size || img.Bounds().Dy() != size {
				t.Fatalf("%dx%d %s bounds = %v", size, size, shader, img.Bounds())
			}
		}
	}
}

func TestShaderValidation(t *testing.T) {
	t.Parallel()
	for _, config := range []Config{
		func() Config { c := DefaultConfig(); c.Shader = Shader(99); return c }(),
		func() Config { c := DefaultConfig(); c.ShaderStrength = -0.1; return c }(),
		func() Config { c := DefaultConfig(); c.ShaderStrength = 1.1; return c }(),
		func() Config { c := DefaultConfig(); c.ShaderStrength = math.NaN(); return c }(),
	} {
		if err := config.Validate(); err == nil {
			t.Fatalf("Validate accepted %+v", config)
		}
	}
}

func TestRenderSVGRejectsShader(t *testing.T) {
	t.Parallel()
	config := DefaultConfig()
	config.Shader = ShaderGloss
	if _, err := RenderSVG("shader-seed", config); err == nil {
		t.Fatal("RenderSVG accepted a shader")
	}
}

func TestThemes(t *testing.T) {
	t.Parallel()
	themes := Themes()
	if len(themes) == 0 {
		t.Fatal("no themes")
	}
	seen := map[string]bool{}
	for _, theme := range themes {
		if theme.Name == "" || seen[theme.Name] {
			t.Fatalf("theme name = %q", theme.Name)
		}
		seen[theme.Name] = true
	}
	studio, err := ParseTheme("studio")
	if err != nil {
		t.Fatal(err)
	}
	config := studio.Apply(DefaultConfig())
	if config.Shader != ShaderSoft || config.Palette != PaletteOcean || config.Padding != 24 {
		t.Fatalf("studio config = %+v", config)
	}
	if _, err := ParseTheme("unknown"); err == nil {
		t.Fatal("ParseTheme accepted an unknown theme")
	}
}
