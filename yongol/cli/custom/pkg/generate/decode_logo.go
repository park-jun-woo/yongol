//ff:func feature=generate type=util control=sequence
//ff:what decodeLogo — 래스터 로고(PNG·WebP)를 디코딩한다. SVG는 래스터화하지 않으므로 nil
package generate

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png" // logo decoder

	_ "golang.org/x/image/webp" // logo decoder
)

// decodeLogo decodes a PNG or WebP logo (ext is its lower-case extension)
// to derive the brand images from. An SVG is not rasterized: it gives nil,
// and every image must then come from the images folder.
func decodeLogo(ext string, data []byte) (image.Image, error) {
	if ext == ".svg" {
		return nil, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("metadata.logo: %w", err)
	}
	return img, nil
}
