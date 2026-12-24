//ff:func feature=style type=util control=sequence
//ff:what hslLinear — hsl()·hsla()를 선형 sRGB로(CSS Color 4의 hsl → rgb 식)
package style

import "math"

// hslLinear converts an opaque hsl()/hsla() color to linear sRGB with the
// CSS Color 4 formula.
func hslLinear(v string) ([3]float64, bool) {
	c, ok := channels(v, [3]float64{360, 100, 100}) // unitless saturation and lightness are percentages too (CSS Color 4)
	h, s, l := math.Mod(math.Mod(c[0], 360)+360, 360), clamp01(c[1]/100), clamp01(c[2]/100)
	f := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		return linearize(l - s*min(l, 1-l)*max(-1, min(k-3, 9-k, 1)))
	}
	return [3]float64{f(0), f(8), f(4)}, ok
}
