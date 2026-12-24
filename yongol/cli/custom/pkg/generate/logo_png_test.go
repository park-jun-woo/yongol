//ff:func feature=generate type=test-helper control=sequence
//ff:what logoPNG — 시험 로고: w×h 투명 PNG를 빨강으로 꽉 채운 것(파생 위치를 픽셀로 확인한다)
package generate

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// logoPNG is a w×h PNG filled with opaque red, as a string for writeTree:
// in a derived image the logo is where the pixels are red.
func logoPNG(w, h int) string {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.String()
}
