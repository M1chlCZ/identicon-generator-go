package identicon

import (
	"bytes"
	"testing"
)

func TestRenderSVG(t *testing.T) {
	config := DefaultConfig()
	config.Width = 64
	config.Height = 64
	config.Padding = 4

	document, err := RenderSVG("svg", config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(document, []byte("<svg")) {
		t.Fatal("the document does not start with an svg element")
	}
	if !bytes.Contains(document, []byte(`viewBox="0 0 64 64"`)) {
		t.Fatal("the document has no view box")
	}
	if !bytes.Contains(document, []byte("<rect")) {
		t.Fatal("a symmetric document has no rectangles")
	}
	if bytes.Contains(document, []byte("<circle")) {
		t.Fatal("a symmetric document has circles")
	}

	config.Style = StyleRings
	document, err = RenderSVG("svg", config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(document, []byte("<circle")) {
		t.Fatal("a rings document has no circles")
	}

	config.Style = StyleMosaic
	document, err = RenderSVG("svg", config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(document, []byte("<rect")) {
		t.Fatal("a mosaic document has no rectangles")
	}

	if _, err := RenderSVG("svg", Config{}); err == nil {
		t.Fatal("RenderSVG accepted an invalid configuration")
	}
}

func TestRenderSVGColors(t *testing.T) {
	config := DefaultConfig()
	config.Width = 32
	config.Height = 32
	config.Foreground = nil

	document, err := RenderSVG("colors", config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(document, []byte("fill=\"#")) {
		t.Fatal("the document has no hex colors")
	}
}
