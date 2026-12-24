//ff:func feature=generate type=util control=sequence
//ff:what placeLogo — size 크기 화면(bg 색, nil이면 투명)의 가운데에 로고를 scale배로 Catmull-Rom 축소·확대해 그린다
package generate

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
)

// placeLogo draws the logo scaled by scale (Catmull-Rom, composited over
// the background) in the middle of a size canvas filled with bg, or left
// transparent when bg is nil. The logo keeps its aspect ratio; its sides
// are rounded to whole pixels, at least 1.
func placeLogo(size image.Point, bg color.Color, logo image.Image, scale float64) *image.NRGBA {
	dst := image.NewNRGBA(image.Rectangle{Max: size})
	if bg != nil {
		draw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	}
	b := logo.Bounds()
	w := max(1, int(math.Round(float64(b.Dx())*scale)))
	h := max(1, int(math.Round(float64(b.Dy())*scale)))
	at := image.Pt((size.X-w)/2, (size.Y-h)/2)
	xdraw.CatmullRom.Scale(dst, image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))}, logo, b, xdraw.Over, nil)
	return dst
}
