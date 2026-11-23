package identicon

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestPalettes(t *testing.T) {
	for _, name := range []string{"hash", "ocean", "forest", "sunset", "mono"} {
		palette, err := ParsePalette(name)
		if err != nil {
			t.Fatalf("ParsePalette(%q): %v", name, err)
		}
		if palette.String() != name {
			t.Fatalf("ParsePalette(%q).String() = %q", name, palette.String())
		}
	}
	if _, err := ParsePalette("unknown"); err == nil {
		t.Fatal("ParsePalette accepted an unknown palette")
	}
}

func TestPaletteChangesOutput(t *testing.T) {
	config := DefaultConfig()
	config.Width = 64
	config.Height = 64

	hashed, err := Render("palette", config)
	if err != nil {
		t.Fatal(err)
	}
	config.Palette = PaletteOcean
	ocean, err := Render("palette", config)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(hashed.(*image.RGBA).Pix, ocean.(*image.RGBA).Pix) {
		t.Fatal("a preset palette produced the same pixels as the hash palette")
	}
}

func TestForegroundOverride(t *testing.T) {
	config := DefaultConfig()
	config.Width = 32
	config.Height = 32
	want := color.RGBA{R: 1, G: 2, B: 3, A: 255}
	config.Foreground = want

	img, err := Render("foreground", config)
	if err != nil {
		t.Fatal(err)
	}
	rgba := img.(*image.RGBA)
	found := false
	for y := 0; y < config.Height; y++ {
		for x := 0; x < config.Width; x++ {
			got := rgba.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			found = true
			if got != want {
				t.Fatalf("pixel (%d, %d) = %v, want %v", x, y, got, want)
			}
		}
	}
	if !found {
		t.Fatal("the renderer drew nothing")
	}
}

func TestPaddingAndBackground(t *testing.T) {
	config := DefaultConfig()
	config.Width = 64
	config.Height = 64
	config.Padding = 8

	img, err := Render("padding", config)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Fatal("the padding is not transparent")
	}
	inner := false
	for y := config.Padding; y < config.Height-config.Padding; y++ {
		for x := config.Padding; x < config.Width-config.Padding; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha != 0 {
				inner = true
			}
		}
	}
	if !inner {
		t.Fatal("the drawing area is empty")
	}

	background := color.RGBA{R: 9, G: 8, B: 7, A: 255}
	config.Background = background
	img, err = Render("padding", config)
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := img.At(0, 0).RGBA()
	if r>>8 != uint32(background.R) || g>>8 != uint32(background.G) ||
		b>>8 != uint32(background.B) || a>>8 != uint32(background.A) {
		t.Fatalf("padding color = %d, %d, %d, %d", r>>8, g>>8, b>>8, a>>8)
	}
}

func TestTransparentRings(t *testing.T) {
	config := DefaultConfig()
	config.Width = 32
	config.Height = 32
	config.Style = StyleRings
	config.Transparent = true

	img, err := Render("rings", config)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Fatal("a transparent ring image has an opaque corner")
	}
}

func TestOutputValidation(t *testing.T) {
	cases := []Config{
		func() Config { c := DefaultConfig(); c.Padding = -1; return c }(),
		func() Config { c := DefaultConfig(); c.Padding = 300; return c }(),
		func() Config { c := DefaultConfig(); c.Palette = 99; return c }(),
	}
	for _, config := range cases {
		if err := config.Validate(); err == nil {
			t.Fatalf("Validate accepted %+v", config)
		}
	}
}
