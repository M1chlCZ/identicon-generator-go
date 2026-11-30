# identicon-generator-go

| Symmetric | Mosaic | Rings |
| :-: | :-: | :-: |
| <img src="docs/previews/symmetric.png" width="180" alt="Symmetric identicon"> | <img src="docs/previews/mosaic.png" width="180" alt="Mosaic identicon"> | <img src="docs/previews/rings.png" width="180" alt="Rings identicon"> |

This is a Go identicon generator. Give it a seed and it draws an avatar. Feed it the same seed twice and you get the same picture. The three images above all use `alice@example.com`; only the style changes.

Everything here runs on the Go standard library, with no other dependencies.

## Install

```sh
go get github.com/M1chlCZ/identicon-generator-go@v0.4.0
```

## Library

`Render` takes a string seed, checks the configuration and returns an error if something is wrong:

```go
package main

import (
	"log"

	identicon "github.com/M1chlCZ/identicon-generator-go"
)

func main() {
	config := identicon.DefaultConfig()
	config.Width = 800
	config.Height = 800
	config.GridSize = 7

	img, err := identicon.Render("alice@example.com", config)
	if err != nil {
		log.Fatal(err)
	}
	if err := identicon.SaveImage(img, "alice.png"); err != nil {
		log.Fatal(err)
	}
}
```

Seeds are hashed with SHA-256, so a seed renders the same on every machine. `WritePNG` writes to any `io.Writer` when you don't want a file:

```go
var buffer bytes.Buffer
if err := identicon.WritePNG(&buffer, img); err != nil {
	log.Fatal(err)
}
```

### Vector output

`RenderSVG` draws the same grid as an SVG document, so the avatar stays sharp at any size:

```go
document, err := identicon.RenderSVG("alice@example.com", config)
if err != nil {
	log.Fatal(err)
}
if err := os.WriteFile("alice.svg", document, 0o644); err != nil {
	log.Fatal(err)
}
```

### Colors and padding

A palette replaces the seed-derived colors. `Padding` adds a margin, `Transparent` drops the background, and `Foreground` or `Background` override single colors:

```go
config.Palette = identicon.PaletteOcean
config.Padding = 16
config.Transparent = true
config.Foreground = color.RGBA{R: 20, G: 20, B: 20, A: 255}
```

`identicon.ParsePalette("ocean")` turns a flag or configuration value into a `Palette`.

### Batch

`GenerateBatch` renders one file per seed and uses a bounded worker pool:

```go
items, err := identicon.GenerateBatch(ctx, seeds, config, identicon.FormatSVG, "avatars", "avatar", 4)
if err != nil {
	log.Fatal(err)
}
if err := identicon.WriteManifest(os.Stdout, items); err != nil {
	log.Fatal(err)
}
```

Each `BatchItem` carries the seed, the file path and the SHA-256 of the written file. `WriteManifest` encodes the items as JSON.

### Legacy API

`GenerateIdenticon` and `GenerateIdenticonWithConfig` are still there. They keep the original integer seeds, MD5 hash and pixel output:

```go
img := identicon.GenerateIdenticon(123)
identicon.SaveImage(img, "legacy.png")
```

These two panic on an invalid configuration. New code should use `Render`.

### Configuration

| Field | Default | Meaning |
| --- | --- | --- |
| `Width` | `420` | Image width in pixels |
| `Height` | `420` | Image height in pixels |
| `GridSize` | `5` | Grid dimension, at least 1 |
| `Grayscale` | `false` | Draw grey cells only |
| `Style` | `StyleSymmetric` | `symmetric`, `mosaic` or `rings` |
| `Padding` | `0` | Margin around the drawing in pixels |
| `Transparent` | `false` | Transparent background; overrides `Background` |
| `Palette` | `PaletteHash` | `hash`, `ocean`, `forest`, `sunset` or `mono` |
| `Foreground` | `nil` | Overrides every drawing color |
| `Background` | `nil` | Fills the canvas |

`Config.Validate` wants positive dimensions, a positive grid size, at least one pixel per grid cell, a padding that leaves a drawing area, and a known palette.

### Styles

`StyleSymmetric` is the classic mirrored grid. `StyleMosaic` uses a denser mirrored grid and three colours. `StyleRings` draws concentric rings:

```go
config := identicon.DefaultConfig()
config.Style = identicon.StyleRings
img, err := identicon.Render("alice@example.com", config)
```

When the style comes from a configuration file or a flag, `identicon.ParseStyle("mosaic")` turns the name into a `Style`.

## CLI

The command writes one identicon or a whole batch:

```sh
go run ./cmd/identicon -seed alice@example.com -out avatars
go run ./cmd/identicon -count 20 -start 1 -out avatars -width 500 -grid 6 -style mosaic
printf 'alice\nbob\n' | go run ./cmd/identicon -seeds - -format svg -palette ocean \
  -padding 16 -out avatars -manifest avatars/manifest.json
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-seed` | empty | Render one identicon from a string seed |
| `-seeds` | empty | Read one seed per line from a file, or `-` for stdin |
| `-count`, `-c` | `150` | Number of images in numeric batch mode |
| `-start` | `1` | First integer seed in numeric batch mode |
| `-out` | `.` | Output directory |
| `-prefix` | `identicon` | File name prefix |
| `-style` | `symmetric` | `symmetric`, `mosaic` or `rings` |
| `-format` | `png` | `png` or `svg` |
| `-palette` | `hash` | `hash`, `ocean`, `forest`, `sunset` or `mono` |
| `-fg`, `-bg` | empty | Drawing or background color as `#RRGGBB` |
| `-padding` | `0` | Margin around the drawing in pixels |
| `-transparent` | `false` | Draw a transparent background |
| `-workers` | CPU count | Concurrent renders in batch mode |
| `-manifest` | empty | Write a JSON manifest of the batch |
| `-width`, `-w` | `420` | Image width in pixels |
| `-height` | `420` | Image height in pixels |
| `-grid`, `-g` | `5` | Grid dimension |
| `-gray` | `false` | Draw grey images |
| `-version` | `false` | Print the version |

Batches are named `identicon_001.png`, `identicon_002.png`, and so on. One seed writes `identicon.png` unless you pass `-prefix`. The manifest lists the seed, file and SHA-256 of every written file.

## HTTP service

`identicon serve` exposes the renderer over HTTP:

```sh
go run ./cmd/identicon serve --addr 127.0.0.1:8080 --max-size 1024
curl -o avatar.png "http://127.0.0.1:8080/v1/identicon/alice@example.com.png?size=256&style=mosaic"
```

| Route | Meaning |
| --- | --- |
| `GET /v1/identicon/{seed}.png` | Render one identicon |
| `GET /healthz` | Liveness check, returns `ok` |
| `GET /version` | Module version |

Query parameters: `size` (16 to `--max-size`), `grid` (1 to 64), `style`
(`symmetric`, `mosaic` or `rings`), `gray` (`true` or `false`) and
`background` (six hex digits, with an optional `#`).

The response carries an `ETag` computed from the PNG bytes and
`Cache-Control: public, max-age=86400`. A matching `If-None-Match` returns
`304 Not Modified`. The server shuts down gracefully on `SIGINT` and
`SIGTERM`.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--addr` | `127.0.0.1:8080` | Listen address |
| `--max-size` | `1024` | Largest accepted image size in pixels |
| `--timeout` | `10s` | Read, write and shutdown timeout |

## Development

```sh
go test -race ./...
go vet ./...
go build ./...
```

The roadmap covers a terminal UI, an HTTP avatar service and release binaries.

## Support

If this project helps you, you can support its development.

[![Support me on Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/m1chl)
<a href="https://buymeacoffee.com/xdujifyzvt"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy me a coffee" height="30"></a>

## Licence

MIT License. See [LICENSE](LICENSE).
