//ff:func feature=generate type=util control=sequence
//ff:what safeScale — 로고의 대각선이 지름 diameter인 원 안에 드는 배율(maskable 안전 영역)
package generate

import (
	"image"
	"math"
)

// safeScale is the scale at which the diagonal of a logo of bounds b is
// diameter long, so the whole logo lies inside a circle of that diameter
// around its centre (the safe zone of a maskable icon).
func safeScale(b image.Rectangle, diameter float64) float64 {
	return diameter / math.Hypot(float64(b.Dx()), float64(b.Dy()))
}
