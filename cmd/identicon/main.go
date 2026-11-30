package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

const version = "0.5.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "identicon:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "serve" {
		return runServe(args[1:])
	}
	config := identicon.DefaultConfig()
	var seed, seedsFile, outDir, prefix, styleName string
	var formatName, paletteName, manifestPath, foreground, background string
	var count, start, workers, padding int
	var transparent, showVersion bool

	flags := flag.NewFlagSet("identicon", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: identicon [flags]")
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
	flags.StringVar(&foreground, "fg", "", "override the drawing color as #RRGGBB")
	flags.StringVar(&background, "bg", "", "fill the background with #RRGGBB")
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
		fmt.Println("identicon", version)
		return nil
	}
	if seed != "" && seedsFile != "" {
		return errors.New("-seed and -seeds cannot be combined")
	}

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
	config.Style = style
	config.Palette = palette
	config.Padding = padding
	config.Transparent = transparent
	if foreground != "" {
		value, err := parseHexColor(foreground)
		if err != nil {
			return fmt.Errorf("-fg: %w", err)
		}
		config.Foreground = value
	}
	if background != "" {
		value, err := parseHexColor(background)
		if err != nil {
			return fmt.Errorf("-bg: %w", err)
		}
		config.Background = value
	}
	if err := config.Validate(); err != nil {
		return err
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

	if seed != "" {
		return writeOne(seed, filepath.Join(outDir, prefix+format.Extension()), config, format)
	}

	seeds, err := batchSeeds(seedsFile, count, start)
	if err != nil {
		return err
	}
	items, err := identicon.GenerateBatch(context.Background(), seeds, config, format, outDir, prefix, workers)
	if err != nil {
		return err
	}
	for _, item := range items {
		fmt.Println(item.File)
	}
	if manifestPath != "" {
		return writeManifest(manifestPath, items)
	}
	return nil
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
	fmt.Println(path)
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
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 {
		return nil, fmt.Errorf("color %q must use #RRGGBB", value)
	}
	channel := func(part string) (uint8, error) {
		number, err := strconv.ParseUint(part, 16, 8)
		return uint8(number), err
	}
	r, err := channel(value[0:2])
	if err != nil {
		return nil, err
	}
	g, err := channel(value[2:4])
	if err != nil {
		return nil, err
	}
	b, err := channel(value[4:6])
	if err != nil {
		return nil, err
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}
