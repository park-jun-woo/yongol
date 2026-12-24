//ff:func feature=manifest type=test-helper control=sequence
//ff:what writeTestPNG — 시험용으로 w×h 투명 PNG를 path에 쓴다(폴더도 만든다)
package manifest

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// writeTestPNG writes a transparent w×h PNG at path, making its folder.
func writeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, buf.Bytes())
}
