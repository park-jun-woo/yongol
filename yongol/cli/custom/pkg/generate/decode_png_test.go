//ff:func feature=generate type=test-helper control=sequence
//ff:what decodePNG — 시험에서 PNG 바이트를 이미지로 디코딩한다(실패면 시험 중단)
package generate

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// decodePNG decodes data as PNG or stops the test.
func decodePNG(t *testing.T, name string, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return img
}
