package main

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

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

func TestRunRejectsInvalidInput(t *testing.T) {
	cases := [][]string{
		{"-seed", "a", "-fg", "red"},
		{"-seed", "a", "-seeds", "x"},
		{"-seed", "a", "-workers", "0"},
		{"-seed", "a", "-palette", "neon"},
		{"-seed", "a", "-format", "gif"},
	}
	for _, args := range cases {
		if err := run(args); err == nil {
			t.Fatalf("run(%v) succeeded", args)
		}
	}
}
