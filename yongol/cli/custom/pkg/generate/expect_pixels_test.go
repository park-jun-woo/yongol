//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what expectPixels — 이미지의 크기와 정해진 점들의 색(NRGBA)을 확인한다
package generate

import (
	"image"
	"image/color"
	"testing"
)

// expectPixels checks that img is size large and that each point of want
// has that colour.
func expectPixels(t *testing.T, name string, img image.Image, size image.Point, want map[image.Point]color.NRGBA) {
	t.Helper()
	if img.Bounds().Size() != size {
		t.Errorf("%s is %v, want %v", name, img.Bounds().Size(), size)
	}
	for p, c := range want {
		if got := color.NRGBAModel.Convert(img.At(p.X, p.Y)).(color.NRGBA); got != c {
			t.Errorf("%s at %v is %v, want %v", name, p, got, c)
		}
	}
}
