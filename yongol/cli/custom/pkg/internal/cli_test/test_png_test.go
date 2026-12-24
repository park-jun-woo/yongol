//ff:func feature=cli type=test-helper control=sequence
//ff:what testPNG — 시험용 w×h 투명 PNG 바이트(writeTree에 넣는 문자열)
package cli_test

import (
	"bytes"
	"image"
	"image/png"
)

// testPNG is a transparent w×h PNG as a string, a file for writeTree.
func testPNG(w, h int) string {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
		panic(err)
	}
	return buf.String()
}
