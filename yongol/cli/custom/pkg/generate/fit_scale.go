//ff:func feature=generate type=util control=sequence
//ff:what fitScale — 로고가 box 안에 비율을 지키며 꽉 차는 배율
package generate

import "image"

// fitScale is the scale that fits a logo of bounds b into box, keeping
// its aspect ratio.
func fitScale(b image.Rectangle, box image.Point) float64 {
	return min(float64(box.X)/float64(b.Dx()), float64(box.Y)/float64(b.Dy()))
}
