//ff:func feature=generate type=util control=sequence
//ff:what encodePNG — 이미지를 PNG 바이트로(기본 압축, 같은 입력이면 같은 바이트)
package generate

import (
	"bytes"
	"image"
	"image/png"
)

// encodePNG encodes img as PNG with the default compression; the same
// image gives the same bytes. An opaque image is written without alpha.
func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
