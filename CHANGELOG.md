# Changelog

## v0.6.1

- Require Go 1.26.11 and use the latest Go 1.26 patch in CI. The previous
  Go 1.25 toolchain made `govulncheck` fail on standard-library advisories
  that are fixed only in Go 1.26.
- Add a theme preview contact sheet to the README.

## v0.6.0

- Add `Shader` finish presets: `none`, `soft`, `gloss`, `glow` and `grain`,
  with `Config.Shader` and `Config.ShaderStrength`. `ShaderNone` keeps the
  flat output byte-for-byte.
- Add `Theme` presets (`flat`, `studio`, `glass`, `paper`, `neon`),
  `Themes()` and `ParseTheme`.
- Add `Preview` rendering in the CLI: `identicon preview -seed ...` prints
  ANSI truecolor half blocks.
- Add `identicon shaders` and `identicon themes` listing commands, plus
  `-theme`, `-shader`, `-shader-strength`, `-json` and `-quiet`.
- Accept `#RGB`, `#RRGGBB` and `#RRGGBBAA` colors. Use the module build
  version for `-version` when available.
- `RenderSVG` rejects shaders with a clear error until the SVG filter support
  lands in v0.7.0.

## v0.5.0

- Add `identicon serve`, an HTTP service over the renderer.
- Serve `GET /v1/identicon/{seed}.png` with `size`, `grid`, `style`, `gray`
  and `background` query parameters, plus `GET /healthz` and `GET /version`.
- Send an `ETag` and `Cache-Control: public, max-age=86400`; a matching
  `If-None-Match` returns `304 Not Modified`.
- Shut down gracefully on `SIGINT` and `SIGTERM`.

## v0.4.0

- Add `RenderSVG` for vector output with the same grid, palette and padding
  rules as `Render`.
- Add `Palette` presets (`PaletteOcean`, `PaletteForest`, `PaletteSunset`,
  `PaletteMono`) and `ParsePalette`, plus `Config.Foreground` and
  `Config.Background` color overrides.
- Add `Config.Padding` and `Config.Transparent` for margins and transparent
  backgrounds.
- Add `GenerateBatch` with a bounded worker pool, `Format`, `BatchItem` and
  `WriteManifest`.
- Add `-seeds`, `-format`, `-palette`, `-fg`, `-bg`, `-padding`,
  `-transparent`, `-workers` and `-manifest` to the CLI.

## v0.3.0

- Add `Style` to `Config`, with `StyleSymmetric`, `StyleMosaic` and
  `StyleRings`.
- Add `ParseStyle` and `Style.String` for configuration and CLI input.
- Add `-style` to the CLI.
- Keep the legacy integer-seed output unchanged.

## v0.2.0

- Add `Config.Validate`, `Render`, `WritePNG` and a fixed `SaveImage`.
- Move the CLI to `cmd/identicon` and add seed, output, prefix and version
  flags.
- Add tests, CI, Dependabot and package documentation.
- Bump the module to Go 1.25.0.
