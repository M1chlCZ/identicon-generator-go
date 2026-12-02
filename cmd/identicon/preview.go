package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

func runPreview(args []string) error {
	flags := flag.NewFlagSet("identicon preview", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	var seed, styleName, shaderName, paletteName, background string
	var width, grid int
	var shaderStrength float64
	flags.StringVar(&seed, "seed", "", "seed to preview (required)")
	flags.StringVar(&styleName, "style", "symmetric", "symmetric, mosaic or rings")
	flags.StringVar(&shaderName, "shader", "none", "none, soft, gloss, glow or grain")
	flags.StringVar(&paletteName, "palette", "hash", "hash, ocean, forest, sunset or mono")
	flags.StringVar(&background, "bg", "#ffffff", "preview background as #RGB, #RRGGBB or #RRGGBBAA")
	flags.IntVar(&width, "width", 40, "preview width in terminal columns")
	flags.IntVar(&grid, "grid", 5, "grid size")
	flags.Float64Var(&shaderStrength, "shader-strength", 0, "shader intensity from 0 to 1 (0 uses the default)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if seed == "" {
		return fmt.Errorf("-seed is required")
	}
	if width < 8 {
		return fmt.Errorf("-width must be at least 8")
	}
	style, err := identicon.ParseStyle(styleName)
	if err != nil {
		return err
	}
	shader, err := identicon.ParseShader(shaderName)
	if err != nil {
		return err
	}
	palette, err := identicon.ParsePalette(paletteName)
	if err != nil {
		return err
	}
	backgroundValue, err := parseHexColor(background)
	if err != nil {
		return fmt.Errorf("-bg: %w", err)
	}

	config := identicon.DefaultConfig()
	config.Width = width
	config.Height = width
	config.GridSize = grid
	config.Style = style
	config.Shader = shader
	config.ShaderStrength = shaderStrength
	config.Palette = palette
	config.Background = backgroundValue
	if err := config.Validate(); err != nil {
		return err
	}
	img, err := identicon.Render(seed, config)
	if err != nil {
		return err
	}
	fmt.Print(previewANSI(img))
	return nil
}

func previewANSI(img image.Image) string {
	bounds := img.Bounds()
	var builder strings.Builder
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 2 {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			top := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			bottom := top
			if y+1 < bounds.Max.Y {
				bottom = color.NRGBAModel.Convert(img.At(x, y+1)).(color.NRGBA)
			}
			fmt.Fprintf(
				&builder,
				"\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				top.R, top.G, top.B, bottom.R, bottom.G, bottom.B,
			)
		}
		builder.WriteString("\x1b[0m\n")
	}
	return builder.String()
}
