package main

import (
	"encoding/json"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stdout
	os.Stdout = writer
	runErr := fn()
	_ = writer.Close()
	os.Stdout = original
	data, readErr := io.ReadAll(reader)
	_ = reader.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(data), runErr
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	args := []string{"-out", dir, "-width", "32", "-height", "32", "-grid", "5"}

	if err := run(append(args, "-count", "2")); err != nil {
		t.Fatal(err)
	}
	if err := run(append(args, "-seed", "alice", "-prefix", "avatar", "-style", "mosaic")); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"identicon_001.png", "identicon_002.png", "avatar.png"} {
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(file); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		file.Close()
	}
}

func TestRunSeedsManifestAndSVG(t *testing.T) {
	dir := t.TempDir()
	seedsPath := filepath.Join(dir, "seeds.txt")
	if err := os.WriteFile(seedsPath, []byte("# people\nalice\n\nbob\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	manifestPath := filepath.Join(dir, "manifest.json")
	args := []string{
		"-seeds", seedsPath,
		"-out", outDir,
		"-width", "32",
		"-height", "32",
		"-format", "svg",
		"-padding", "4",
		"-palette", "ocean",
		"-manifest", manifestPath,
		"-workers", "2",
	}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"identicon_001.svg", "identicon_002.svg"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var items []identicon.BatchItem
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Seed != "alice" || items[1].Seed != "bob" {
		t.Fatalf("manifest = %+v", items)
	}
}

func TestRunSingleSVG(t *testing.T) {
	dir := t.TempDir()
	args := []string{
		"-seed", "alice",
		"-out", dir,
		"-format", "svg",
		"-prefix", "avatar",
		"-width", "32",
		"-height", "32",
	}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "avatar.svg")); err != nil {
		t.Fatal(err)
	}
}

func TestRunShaderThemeAndJSON(t *testing.T) {
	dir := t.TempDir()
	output, err := captureStdout(t, func() error {
		return run([]string{
			"-seed", "alice",
			"-out", dir,
			"-width", "96",
			"-height", "96",
			"-shader", "gloss",
			"-theme", "studio",
			"-json",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	var summary cliResult
	if err := json.Unmarshal([]byte(output), &summary); err != nil {
		t.Fatalf("JSON output: %v\n%s", err, output)
	}
	if summary.Shader != "gloss" || summary.Palette != "ocean" || len(summary.Files) != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if _, err := os.Stat(filepath.Join(dir, "identicon.png")); err != nil {
		t.Fatal(err)
	}

	output, err = captureStdout(t, func() error {
		return run([]string{
			"-seed", "alice",
			"-out", dir,
			"-prefix", "quiet",
			"-width", "32",
			"-height", "32",
			"-quiet",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if output != "" {
		t.Fatalf("quiet output = %q", output)
	}
}

func TestRunRejectsShaderForSVG(t *testing.T) {
	dir := t.TempDir()
	err := run([]string{
		"-seed", "alice",
		"-out", dir,
		"-format", "svg",
		"-shader", "glow",
		"-width", "32",
		"-height", "32",
	})
	if err == nil || !strings.Contains(err.Error(), "SVG") {
		t.Fatalf("error = %v", err)
	}
}

func TestPreviewAndLists(t *testing.T) {
	output, err := captureStdout(t, func() error {
		return run([]string{
			"preview",
			"-seed", "alice",
			"-width", "12",
			"-grid", "5",
			"-shader", "glow",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output, "\x1b[38;2;") || !strings.Contains(output, "▀") {
		t.Fatalf("preview output = %q", output)
	}

	output, err = captureStdout(t, func() error {
		return run([]string{"shaders"})
	})
	if err != nil || !strings.Contains(output, "gloss") {
		t.Fatalf("shaders output = %q, %v", output, err)
	}
	output, err = captureStdout(t, func() error {
		return run([]string{"themes"})
	})
	if err != nil || !strings.Contains(output, "studio") {
		t.Fatalf("themes output = %q, %v", output, err)
	}
}

func TestParseHexColor(t *testing.T) {
	for _, value := range []string{"#fff", "#ffffff", "#ffffffff"} {
		if _, err := parseHexColor(value); err != nil {
			t.Fatalf("parseHexColor(%q): %v", value, err)
		}
	}
	for _, value := range []string{"", "red", "#ff", "#fffff", "#gggggg"} {
		if _, err := parseHexColor(value); err == nil {
			t.Fatalf("parseHexColor(%q) succeeded", value)
		}
	}
}

func TestRunRejectsInvalidInput(t *testing.T) {
	cases := [][]string{
		{"-seed", "a", "-fg", "red"},
		{"-seed", "a", "-seeds", "x"},
		{"-seed", "a", "-workers", "0"},
		{"-seed", "a", "-palette", "neon"},
		{"-seed", "a", "-format", "gif"},
		{"-seed", "a", "-shader", "chrome"},
		{"-seed", "a", "-theme", "unknown"},
		{"-seed", "a", "-shader-strength", "2"},
	}
	for _, args := range cases {
		if err := run(args); err == nil {
			t.Fatalf("run(%v) succeeded", args)
		}
	}
}
