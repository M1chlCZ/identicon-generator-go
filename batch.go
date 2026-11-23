package identicon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Format is an output file format.
type Format uint8

const (
	// FormatPNG writes raster PNG images.
	FormatPNG Format = iota
	// FormatSVG writes vector SVG documents.
	FormatSVG
)

// String returns the CLI name of the format.
func (f Format) String() string {
	switch f {
	case FormatPNG:
		return "png"
	case FormatSVG:
		return "svg"
	default:
		return "unknown"
	}
}

// Extension returns the file extension for the format.
func (f Format) Extension() string {
	if f == FormatSVG {
		return ".svg"
	}
	return ".png"
}

// ParseFormat converts a CLI name into a Format.
func ParseFormat(name string) (Format, error) {
	switch strings.ToLower(name) {
	case "png":
		return FormatPNG, nil
	case "svg":
		return FormatSVG, nil
	default:
		return 0, fmt.Errorf("unknown format %q", name)
	}
}

// BatchItem describes one file written by [GenerateBatch].
type BatchItem struct {
	Seed   string `json:"seed"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// GenerateBatch renders one file per seed and returns the results in seed
// order.
//
// Files are named PREFIX_001, PREFIX_002 and so on with the extension of the
// requested format. Up to workers renders run at the same time. The first
// error cancels the remaining work.
func GenerateBatch(ctx context.Context, seeds []string, config Config, format Format, outDir, prefix string, workers int) ([]BatchItem, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if len(seeds) == 0 {
		return nil, fmt.Errorf("no seeds to render")
	}
	if format > FormatSVG {
		return nil, fmt.Errorf("unknown format %d", format)
	}
	if workers < 1 {
		return nil, fmt.Errorf("workers must be at least 1, got %d", workers)
	}
	if prefix == "" || strings.ContainsAny(prefix, `/\`) {
		return nil, fmt.Errorf("prefix must be a file name without path separators")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	items := make([]BatchItem, len(seeds))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wait     sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)
	jobs := make(chan int)
	wait.Add(workers)
	for range workers {
		go func() {
			defer wait.Done()
			for index := range jobs {
				if ctx.Err() != nil {
					return
				}
				item, err := writeBatchItem(seeds[index], index, config, format, outDir, prefix)
				if err != nil {
					errOnce.Do(func() {
						firstErr = err
						cancel()
					})
					return
				}
				items[index] = item
			}
		}()
	}

send:
	for index := range seeds {
		select {
		case jobs <- index:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wait.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// WriteManifest writes the batch results as an indented JSON array.
func WriteManifest(w io.Writer, items []BatchItem) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(items)
}

func writeBatchItem(seed string, index int, config Config, format Format, outDir, prefix string) (BatchItem, error) {
	name := fmt.Sprintf("%s_%03d%s", prefix, index+1, format.Extension())
	path := filepath.Join(outDir, name)

	var data []byte
	if format == FormatSVG {
		document, err := RenderSVG(seed, config)
		if err != nil {
			return BatchItem{}, err
		}
		data = document
	} else {
		img, err := Render(seed, config)
		if err != nil {
			return BatchItem{}, err
		}
		var buffer bytes.Buffer
		if err := WritePNG(&buffer, img); err != nil {
			return BatchItem{}, err
		}
		data = buffer.Bytes()
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return BatchItem{}, err
	}
	sum := sha256.Sum256(data)
	return BatchItem{Seed: seed, File: path, SHA256: hex.EncodeToString(sum[:])}, nil
}
