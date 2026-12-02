package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

var shaderDescriptions = map[identicon.Shader]string{
	identicon.ShaderNone:  "flat output; the current behavior",
	identicon.ShaderSoft:  "gentle bevel, inner shadow and drop shadow",
	identicon.ShaderGloss: "strong bevel and diagonal specular highlight",
	identicon.ShaderGlow:  "soft colored halo around the drawing",
	identicon.ShaderGrain: "deterministic fine grain",
}

func runShaders(args []string) error {
	flags := flag.NewFlagSet("identicon shaders", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	jsonOutput := flags.Bool("json", false, "print machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *jsonOutput {
		type entry struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		entries := make([]entry, 0, len(identicon.Shaders()))
		for _, shader := range identicon.Shaders() {
			entries = append(entries, entry{Name: shader.String(), Description: shaderDescriptions[shader]})
		}
		return writeJSON(os.Stdout, entries)
	}
	for _, shader := range identicon.Shaders() {
		fmt.Fprintf(os.Stdout, "%-6s %s\n", shader, shaderDescriptions[shader])
	}
	return nil
}

func runThemes(args []string) error {
	flags := flag.NewFlagSet("identicon themes", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	jsonOutput := flags.Bool("json", false, "print machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	themes := identicon.Themes()
	if *jsonOutput {
		entries := make([]map[string]any, 0, len(themes))
		for _, theme := range themes {
			entries = append(entries, map[string]any{
				"name":        theme.Name,
				"description": theme.Description,
				"palette":     theme.Palette.String(),
				"shader":      theme.Shader.String(),
				"padding":     theme.Padding,
				"transparent": theme.Transparent,
			})
		}
		return writeJSON(os.Stdout, entries)
	}
	for _, theme := range themes {
		fmt.Fprintf(os.Stdout, "%-7s %s\n", theme.Name, theme.Description)
	}
	return nil
}
