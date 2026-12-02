package identicon

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/color"
)

// RenderSVG draws an identicon as an SVG document.
//
// The output follows the same grid, palette and padding rules as [Render].
func RenderSVG(seed string, config Config) ([]byte, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if config.Shader != ShaderNone {
		return nil, fmt.Errorf("shader %q is not supported for SVG output yet", config.Shader)
	}
	hash := sha256.Sum256([]byte(seed))
	return renderSVG(hash[:], config), nil
}

func renderSVG(hash []byte, config Config) []byte {
	var document bytes.Buffer
	fmt.Fprintf(
		&document,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		config.Width, config.Height, config.Width, config.Height,
	)

	if !config.Transparent {
		if config.Background != nil {
			fmt.Fprintf(&document, `<rect width="%d" height="%d" fill="%s"/>`,
				config.Width, config.Height, hexColor(config.Background))
		} else if config.Style == StyleRings {
			background := color.Color(color.White)
			if config.Grayscale {
				background = color.Gray{Y: 255}
			}
			fmt.Fprintf(&document, `<rect width="%d" height="%d" fill="%s"/>`,
				config.Width, config.Height, hexColor(background))
		}
	}

	width := config.Width - 2*config.Padding
	height := config.Height - 2*config.Padding
	switch config.Style {
	case StyleMosaic:
		writeMosaicSVG(&document, hash, config, width, height)
	case StyleRings:
		writeRingsSVG(&document, hash, config, width, height)
	default:
		writeSymmetricSVG(&document, hash, config, width, height)
	}

	document.WriteString("</svg>")
	return document.Bytes()
}

func writeSymmetricSVG(document *bytes.Buffer, hash []byte, config Config, width, height int) {
	cellWidth := width / config.GridSize
	cellHeight := height / config.GridSize
	for i := 0; i < config.GridSize; i++ {
		for j := 0; j < config.GridSize/2+1; j++ {
			value := hash[(i*config.GridSize+j)%16]
			if value%2 != 0 {
				continue
			}
			col := hexColor(symmetricColor(config, hash, i, int(value)))
			writeRect(document, config.Padding+j*cellWidth, config.Padding+i*cellHeight, cellWidth, cellHeight, col)
			writeRect(document, config.Padding+(config.GridSize-1-j)*cellWidth, config.Padding+i*cellHeight, cellWidth, cellHeight, col)
		}
	}
}

func writeMosaicSVG(document *bytes.Buffer, hash []byte, config Config, width, height int) {
	grid := config.GridSize * 2
	if grid > width {
		grid = width
	}
	if grid > height {
		grid = height
	}
	cellWidth := width / grid
	cellHeight := height / grid
	colors := drawingColors(config, hash)
	for y := 0; y < grid; y++ {
		for x := 0; x < grid/2+1; x++ {
			value := hash[(y*grid+x)%len(hash)]
			if value%3 == 0 {
				continue
			}
			col := hexColor(colors[int(value)%len(colors)])
			writeRect(document, config.Padding+x*cellWidth, config.Padding+y*cellHeight, cellWidth, cellHeight, col)
			writeRect(document, config.Padding+(grid-1-x)*cellWidth, config.Padding+y*cellHeight, cellWidth, cellHeight, col)
		}
	}
}

func writeRingsSVG(document *bytes.Buffer, hash []byte, config Config, width, height int) {
	centerX := float64(config.Padding) + float64(width)/2
	centerY := float64(config.Padding) + float64(height)/2
	radius := float64(min(width, height)) / 2
	bands := config.GridSize * 2
	colors := drawingColors(config, hash)
	for band := bands - 1; band >= 0; band-- {
		if band%2 == 1 {
			continue
		}
		col := hexColor(colors[(band/2)%len(colors)])
		fmt.Fprintf(document, `<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s"/>`,
			centerX, centerY, radius*float64(band+1)/float64(bands), col)
	}
}

func writeRect(document *bytes.Buffer, x, y, width, height int, fill string) {
	fmt.Fprintf(document, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
		x, y, width, height, fill)
}

func hexColor(value color.Color) string {
	r, g, b, _ := value.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", uint8(r>>8), uint8(g>>8), uint8(b>>8))
}
