package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

const version = "0.6.1"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "identicon:", err)
		os.Exit(1)
	}
}

func versionString() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" &&
		info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return version
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "serve":
			return runServe(args[1:])
		case "preview":
			return runPreview(args[1:])
		case "shaders":
			return runShaders(args[1:])
		case "themes":
			return runThemes(args[1:])
		}
	}
	config := identicon.DefaultConfig()
	var seed, seedsFile, outDir, prefix, styleName string
	var formatName, paletteName, manifestPath, foreground, background string
	var themeName, shaderName string
	var count, start, workers, padding int
	var shaderStrength float64
	var transparent, showVersion, jsonOutput, quiet bool

	flags := flag.NewFlagSet("identicon", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: identicon [flags]")
		fmt.Fprintln(flags.Output(), "       identicon preview [flags]")
		fmt.Fprintln(flags.Output(), "       identicon shaders [flags]")
		fmt.Fprintln(flags.Output(), "       identicon themes [flags]")
		fmt.Fprintln(flags.Output(), "       identicon serve [flags]")
		flags.PrintDefaults()
		fmt.Fprintln(flags.Output(), "\nrun `identicon serve -h` for the HTTP service flags")
	}
	flags.StringVar(&seed, "seed", "", "render one identicon from this string seed")
	flags.StringVar(&seedsFile, "seeds", "", "read one string seed per line from a file, or - for stdin")
	flags.IntVar(&count, "count", 150, "number of images in numeric batch mode")
	flags.IntVar(&count, "c", 150, "shorthand for -count")
	flags.IntVar(&start, "start", 1, "first seed in numeric batch mode")
	flags.StringVar(&outDir, "out", ".", "output directory")
	flags.StringVar(&prefix, "prefix", "identicon", "file name prefix")
	flags.StringVar(&styleName, "style", "symmetric", "symmetric, mosaic or rings")
	flags.StringVar(&formatName, "format", "png", "png or svg")
	flags.StringVar(&paletteName, "palette", "hash", "hash, ocean, forest, sunset or mono")
	flags.StringVar(&themeName, "theme", "", "theme preset: flat, studio, glass, paper or neon")
	flags.StringVar(&shaderName, "shader", "none", "shader: none, soft, gloss, glow or grain")
	flags.Float64Var(&shaderStrength, "shader-strength", 0, "shader intensity from 0 to 1 (0 uses the default)")
	flags.StringVar(&foreground, "fg", "", "override the drawing color as #RGB, #RRGGBB or #RRGGBBAA")
	flags.StringVar(&background, "bg", "", "fill the background with #RGB, #RRGGBB or #RRGGBBAA")
	flags.IntVar(&padding, "padding", 0, "margin around the drawing in pixels")
	flags.BoolVar(&transparent, "transparent", false, "draw a transparent background")
	flags.IntVar(&workers, "workers", runtime.NumCPU(), "concurrent renders in batch mode")
	flags.StringVar(&manifestPath, "manifest", "", "write a JSON manifest of the batch to this file")
	flags.IntVar(&config.Width, "width", config.Width, "image width in pixels")
	flags.IntVar(&config.Width, "w", config.Width, "shorthand for -width")
	flags.IntVar(&config.Height, "height", config.Height, "image height in pixels")
	flags.IntVar(&config.GridSize, "grid", config.GridSize, "grid size (positive)")
	flags.IntVar(&config.GridSize, "g", config.GridSize, "shorthand for -grid")
	flags.BoolVar(&config.Grayscale, "gray", config.Grayscale, "generate grayscale images")
	flags.BoolVar(&jsonOutput, "json", false, "print a JSON summary")
	flags.BoolVar(&quiet, "quiet", false, "suppress per-file output")
	flags.BoolVar(&showVersion, "version", false, "print the version")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if showVersion {
		fmt.Println("identicon", versionString())
		return nil
	}
	if seed != "" && seedsFile != "" {
		return errors.New("-seed and -seeds cannot be combined")
	}

	set := map[string]bool{}
	flags.Visit(func(flag *flag.Flag) {
		set[flag.Name] = true
	})

	style, err := identicon.ParseStyle(styleName)
	if err != nil {
		return err
	}
	format, err := identicon.ParseFormat(formatName)
	if err != nil {
		return err
	}
	palette, err := identicon.ParsePalette(paletteName)
	if err != nil {
		return err
	}
	shader, err := identicon.ParseShader(shaderName)
	if err != nil {
		return err
	}
	config.Style = style
	if themeName != "" {
		theme, themeErr := identicon.ParseTheme(themeName)
		if themeErr != nil {
			return themeErr
		}
		config = theme.Apply(config)
	}
	if themeName == "" || set["palette"] {
		config.Palette = palette
	}
	if themeName == "" || set["shader"] {
		config.Shader = shader
	}
	if set["shader-strength"] {
		config.ShaderStrength = shaderStrength
	}
	if themeName == "" || set["padding"] {
		config.Padding = padding
	}
	if set["transparent"] {
		config.Transparent = transparent
	}
	if foreground != "" {
		value, err := parseHexColor(foreground)
		if err != nil {
			return fmt.Errorf("-fg: %w", err)
		}
		config.Foreground = value
	}
	if set["bg"] {
		value, err := parseHexColor(background)
		if err != nil {
			return fmt.Errorf("-bg: %w", err)
		}
		config.Background = value
		if !set["transparent"] {
			config.Transparent = false
		}
	}
	if err := config.Validate(); err != nil {
		return err
	}
	if format == identicon.FormatSVG && config.Shader != identicon.ShaderNone {
		return errors.New("shaders are not supported for SVG output yet")
	}
	if prefix == "" || strings.ContainsAny(prefix, `/\`) {
		return errors.New("prefix must be a file name without path separators")
	}
	if start < 0 {
		return errors.New("start must not be negative")
	}
	if workers < 1 {
		return errors.New("workers must be at least 1")
	}

	effectiveStrength := config.ShaderStrength
	if effectiveStrength == 0 && config.Shader != identicon.ShaderNone {
		effectiveStrength = identicon.DefaultShaderStrength
	}
	summary := cliResult{
		Style:          config.Style.String(),
		Shader:         config.Shader.String(),
		ShaderStrength: effectiveStrength,
		Palette:        config.Palette.String(),
		Width:          config.Width,
		Height:         config.Height,
		Grid:           config.GridSize,
		Format:         format.String(),
		Files:          []string{},
	}
	if seed != "" {
		path := filepath.Join(outDir, prefix+format.Extension())
		if err := writeOne(seed, path, config, format); err != nil {
			return err
		}
		summary.Seed = seed
		summary.Files = append(summary.Files, path)
		if jsonOutput {
			return writeJSON(os.Stdout, summary)
		}
		if !quiet {
			fmt.Println(path)
		}
		return nil
	}

	seeds, err := batchSeeds(seedsFile, count, start)
	if err != nil {
		return err
	}
	items, err := identicon.GenerateBatch(context.Background(), seeds, config, format, outDir, prefix, workers)
	if err != nil {
		return err
	}
	summary.Count = len(items)
	summary.Files = make([]string, 0, len(items))
	for _, item := range items {
		summary.Files = append(summary.Files, item.File)
		if !quiet && !jsonOutput {
			fmt.Println(item.File)
		}
	}
	if manifestPath != "" {
		if err := writeManifest(manifestPath, items); err != nil {
			return err
		}
		summary.Manifest = manifestPath
	}
	if jsonOutput {
		return writeJSON(os.Stdout, summary)
	}
	return nil
}

type cliResult struct {
	Seed           string   `json:"seed,omitempty"`
	Count          int      `json:"count,omitempty"`
	Style          string   `json:"style"`
	Shader         string   `json:"shader"`
	ShaderStrength float64  `json:"shader_strength,omitempty"`
	Palette        string   `json:"palette"`
	Width          int      `json:"width"`
	Height         int      `json:"height"`
	Grid           int      `json:"grid"`
	Format         string   `json:"format"`
	Manifest       string   `json:"manifest,omitempty"`
	Files          []string `json:"files"`
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func batchSeeds(seedsFile string, count, start int) ([]string, error) {
	if seedsFile != "" {
		return readSeeds(seedsFile)
	}
	if count < 1 {
		return nil, errors.New("count must be at least 1")
	}
	seeds := make([]string, 0, count)
	for i := 0; i < count; i++ {
		seeds = append(seeds, strconv.Itoa(start+i))
	}
	return seeds, nil
}

func readSeeds(path string) ([]string, error) {
	var reader io.Reader
	if path == "-" {
		reader = os.Stdin
	} else {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		reader = file
	}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var seeds []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		seeds = append(seeds, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(seeds) == 0 {
		return nil, errors.New("no seeds found")
	}
	return seeds, nil
}

func writeOne(seed, path string, config identicon.Config, format identicon.Format) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if format == identicon.FormatSVG {
		document, err := identicon.RenderSVG(seed, config)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, document, 0o644); err != nil {
			return err
		}
	} else {
		img, err := identicon.Render(seed, config)
		if err != nil {
			return err
		}
		if err := identicon.SaveImage(img, path); err != nil {
			return err
		}
	}
	return nil
}

func writeManifest(path string, items []identicon.BatchItem) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := identicon.WriteManifest(file, items); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func parseHexColor(value string) (color.Color, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	channel := func(part string) (uint8, error) {
		number, err := strconv.ParseUint(part, 16, 8)
		return uint8(number), err
	}
	switch len(value) {
	case 3:
		r, err := channel(strings.Repeat(value[0:1], 2))
		if err != nil {
			break
		}
		g, err := channel(strings.Repeat(value[1:2], 2))
		if err != nil {
			break
		}
		b, err := channel(strings.Repeat(value[2:3], 2))
		if err != nil {
			break
		}
		return color.RGBA{R: r, G: g, B: b, A: 255}, nil
	case 6:
		r, err := channel(value[0:2])
		if err != nil {
			break
		}
		g, err := channel(value[2:4])
		if err != nil {
			break
		}
		b, err := channel(value[4:6])
		if err != nil {
			break
		}
		return color.RGBA{R: r, G: g, B: b, A: 255}, nil
	case 8:
		r, err := channel(value[0:2])
		if err != nil {
			break
		}
		g, err := channel(value[2:4])
		if err != nil {
			break
		}
		b, err := channel(value[4:6])
		if err != nil {
			break
		}
		a, err := channel(value[6:8])
		if err != nil {
			break
		}
		return color.RGBA{R: r, G: g, B: b, A: a}, nil
	}
	return nil, fmt.Errorf("color %q must use #RGB, #RRGGBB or #RRGGBBAA", value)
}
