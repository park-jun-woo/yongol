//ff:func feature=manifest type=util control=sequence
//ff:what readLogo — 로고 파일을 읽는다: SVG는 있는지만, PNG·WebP는 크기를 디코딩한다
package manifest

import (
	"bytes"
	"image"
	_ "image/png" // logo decoder
	"os"

	_ "golang.org/x/image/webp" // logo decoder
)

// readLogo reads the logo at path. An SVG is only read, not decoded; a
// PNG or WebP is decoded far enough to know its size.
func readLogo(path string) brandFile {
	data, err := os.ReadFile(path)
	if err != nil {
		return brandFile{Problem: "cannot be read: " + err.Error()}
	}
	if logoSVG(path) {
		return brandFile{}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return brandFile{Problem: "is not a PNG or WebP image: " + err.Error()}
	}
	return brandFile{Sizes: []image.Point{{cfg.Width, cfg.Height}}}
}
