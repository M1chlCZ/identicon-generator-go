# identicon-generator-go

## Screenshots

| Symmetric | Mosaic | Rings |
| :-: | :-: | :-: |
| <img src="docs/previews/symmetric.png" width="180" alt="Symmetric identicon"> | <img src="docs/previews/mosaic.png" width="180" alt="Mosaic identicon"> | <img src="docs/previews/rings.png" width="180" alt="Rings identicon"> |

| Soft | Gloss | Glow | Grain |
| :-: | :-: | :-: | :-: |
| <img src="docs/previews/shader-soft.png" width="180" alt="Soft shader"> | <img src="docs/previews/shader-gloss.png" width="180" alt="Gloss shader"> | <img src="docs/previews/shader-glow.png" width="180" alt="Glow shader"> | <img src="docs/previews/shader-grain.png" width="180" alt="Grain shader"> |

This is a Go identicon generator. Give it a seed and it draws an avatar. Feed it the same seed twice and you get the same picture. Every image above uses `alice@example.com`; the style and shader change the look.

Everything here runs on the Go standard library, with no other dependencies.

## Install

```sh
go get github.com/M1chlCZ/identicon-generator-go@v0.6.1
```

## Library

`Render` takes a string seed, checks the configuration and returns an error if something is wrong. The shader and theme presets are optional; the zero values keep the flat output.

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
| `Shader` | `ShaderNone` | `none`, `soft`, `gloss`, `glow` or `grain` |
| `ShaderStrength` | `0` | `0` uses `DefaultShaderStrength`; otherwise `0` to `1` |

`Config.Validate` wants positive dimensions, a positive grid size, at least one pixel per grid cell, a padding that leaves a drawing area, a known palette and shader, and a shader strength between `0` and `1`.

### Styles

`StyleSymmetric` is the classic mirrored grid. `StyleMosaic` uses a denser mirrored grid and three colours. `StyleRings` draws concentric rings:

```go
config := identicon.DefaultConfig()
config.Style = identicon.StyleRings
img, err := identicon.Render("alice@example.com", config)
```

When the style comes from a configuration file or a flag, `identicon.ParseStyle("mosaic")` turns the name into a `Style`.

### Shaders

A shader is a deterministic finish pass over the finished icon. It uses only
the standard library, so the module keeps its zero dependencies:

| Shader | Result |
| --- | --- |
| `none` | Flat output; the zero value and the v0.5.0 behavior |
| `soft` | Gentle bevel, inner shadow and a small drop shadow |
| `gloss` | Stronger bevel and a diagonal specular highlight |
| `glow` | Soft colored halo around the drawing |
| `grain` | Deterministic fine grain |

```go
config := identicon.DefaultConfig()
config.Shader = identicon.ShaderGloss
config.ShaderStrength = 0.7
img, err := identicon.Render("alice@example.com", config)
```

`identicon.ParseShader("gloss")` converts a flag or configuration value.
`ShaderStrength` is clamped to `0`–`1`; `0` selects
`DefaultShaderStrength` (`0.6`). The shader derives its noise and glow from
the seed, so the same seed always produces the same pixels. Use
`ShaderNone` to keep the flat output byte-for-byte.

SVG output does not apply shaders yet. `RenderSVG` returns an error when
`Config.Shader` is not `ShaderNone`; vector filters arrive in v0.7.0.

### Themes

Themes bundle a palette, shader, padding and surface:

```go
theme, err := identicon.ParseTheme("studio")
if err != nil {
	return err
}
config := theme.Apply(identicon.DefaultConfig())
img, err := identicon.Render("alice@example.com", config)
```

`identicon.Themes()` returns every preset. The built-ins are `flat`, `studio`,
`glass`, `paper` and `neon`. Explicit config fields can override any theme
field after `Apply`. For SVG output, clear `Config.Shader` after `Apply`
(shaders are not supported in SVG until v0.7.0).

<img src="docs/previews/themes.png" width="960" alt="flat, studio, glass, paper and neon theme presets">

## CLI

The command writes one identicon or a whole batch:

```sh
go run ./cmd/identicon -seed alice@example.com -out avatars
go run ./cmd/identicon -count 20 -start 1 -out avatars -width 500 -grid 6 -style mosaic
go run ./cmd/identicon -seed alice@example.com -theme studio -out avatars
printf 'alice\nbob\n' | go run ./cmd/identicon -seeds - -format svg -palette ocean \
  -padding 16 -out avatars -manifest avatars/manifest.json
```

Preview an icon in the terminal before writing a file:

```sh
go run ./cmd/identicon preview -seed alice@example.com -style rings -shader glow -width 48
go run ./cmd/identicon shaders
go run ./cmd/identicon themes
```

<img src="docs/previews/cli-preview.png" width="780" alt="identicon preview command in a terminal">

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
| `-theme` | empty | `flat`, `studio`, `glass`, `paper` or `neon` |
| `-shader` | `none` | `none`, `soft`, `gloss`, `glow` or `grain` |
| `-shader-strength` | `0` | Shader intensity from `0` to `1`; `0` uses the default |
| `-fg`, `-bg` | empty | Drawing or background color as `#RGB`, `#RRGGBB` or `#RRGGBBAA` |
| `-padding` | `0` | Margin around the drawing in pixels |
| `-transparent` | `false` | Draw a transparent background |
| `-workers` | CPU count | Concurrent renders in batch mode |
| `-manifest` | empty | Write a JSON manifest of the batch |
| `-json` | `false` | Print the resolved settings and files as JSON |
| `-quiet` | `false` | Suppress per-file output |
| `-width`, `-w` | `420` | Image width in pixels |
| `-height` | `420` | Image height in pixels |
| `-grid`, `-g` | `5` | Grid dimension |
| `-gray` | `false` | Draw grey images |
| `-version` | `false` | Print the version |

Explicit flags override a theme. For example, `-theme studio -palette sunset`
keeps the theme surface and shader but uses the sunset palette. Batches are
named `identicon_001.png`, `identicon_002.png`, and so on. One seed writes
`identicon.png` unless you pass `-prefix`. The manifest lists the seed, file
and SHA-256 of every written file.

`preview` accepts `-seed`, `-style`, `-shader`, `-shader-strength`, `-palette`,
`-bg`, `-grid` and `-width`. It renders ANSI truecolor half blocks and never
writes a file.

`shaders` and `themes` list the presets; both accept `-json`.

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

The HTTP service is available at `identicon serve`. The next planned releases
add SVG shader filters and the same shader parameters to the HTTP service
(v0.7.0), then advanced shaders and an interactive terminal UI (v0.8.0).

## Support

If this project helps you, you can support its development.

[![Support me on Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/m1chl)
<a href="https://buymeacoffee.com/xdujifyzvt"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy me a coffee" height="30"></a>

## Licence

MIT License. See [LICENSE](LICENSE).
