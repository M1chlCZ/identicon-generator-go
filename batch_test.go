package identicon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateBatch(t *testing.T) {
	dir := t.TempDir()
	config := DefaultConfig()
	config.Width = 32
	config.Height = 32
	seeds := []string{"alice", "bob", "carol"}

	items, err := GenerateBatch(context.Background(), seeds, config, FormatPNG, dir, "avatar", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != len(seeds) {
		t.Fatalf("items = %d, want %d", len(items), len(seeds))
	}
	for index, item := range items {
		if item.Seed != seeds[index] {
			t.Fatalf("item %d seed = %q, want %q", index, item.Seed, seeds[index])
		}
		wantName := fmt.Sprintf("avatar_%03d.png", index+1)
		if filepath.Base(item.File) != wantName {
			t.Fatalf("item %d file = %q, want %q", index, item.File, wantName)
		}
		data, err := os.ReadFile(item.File)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if item.SHA256 != hex.EncodeToString(sum[:]) {
			t.Fatalf("item %d hash does not match the file", index)
		}
	}

	var manifest bytes.Buffer
	if err := WriteManifest(&manifest, items); err != nil {
		t.Fatal(err)
	}
	var decoded []BatchItem
	if err := json.Unmarshal(manifest.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != len(items) || decoded[1].Seed != "bob" {
		t.Fatalf("manifest = %+v", decoded)
	}
}

func TestGenerateBatchSVG(t *testing.T) {
	dir := t.TempDir()
	config := DefaultConfig()
	config.Width = 32
	config.Height = 32

	items, err := GenerateBatch(context.Background(), []string{"alice"}, config, FormatSVG, dir, "vector", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || filepath.Ext(items[0].File) != ".svg" {
		t.Fatalf("items = %+v", items)
	}
	data, err := os.ReadFile(items[0].File)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("<svg")) {
		t.Fatal("the batch did not write an svg document")
	}
}

func TestGenerateBatchErrors(t *testing.T) {
	config := DefaultConfig()
	cases := []struct {
		name    string
		seeds   []string
		prefix  string
		workers int
	}{
		{"no seeds", nil, "x", 1},
		{"no workers", []string{"a"}, "x", 0},
		{"bad prefix", []string{"a"}, "../x", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := GenerateBatch(context.Background(), tc.seeds, config, FormatPNG, t.TempDir(), tc.prefix, tc.workers); err == nil {
				t.Fatal("GenerateBatch accepted invalid input")
			}
		})
	}
}

func TestFormat(t *testing.T) {
	for _, name := range []string{"png", "svg"} {
		format, err := ParseFormat(name)
		if err != nil {
			t.Fatal(err)
		}
		if format.String() != name {
			t.Fatalf("ParseFormat(%q).String() = %q", name, format.String())
		}
	}
	if _, err := ParseFormat("gif"); err == nil {
		t.Fatal("ParseFormat accepted an unknown format")
	}
	if FormatSVG.Extension() != ".svg" || FormatPNG.Extension() != ".png" {
		t.Fatal("unexpected file extensions")
	}
}
