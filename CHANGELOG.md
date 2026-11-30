# Changelog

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
