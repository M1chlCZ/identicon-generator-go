package identicon

import "testing"

func BenchmarkRenderShaders(b *testing.B) {
	for _, shader := range Shaders() {
		b.Run(shader.String(), func(b *testing.B) {
			config := DefaultConfig()
			config.Shader = shader
			for b.Loop() {
				if _, err := Render("benchmark-seed", config); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
