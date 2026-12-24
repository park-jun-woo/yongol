//ff:func feature=style type=util control=sequence
//ff:what rgbLinear — rgb()·rgba()를 선형 sRGB로
package style

// rgbLinear converts an opaque rgb()/rgba() color (0-255 or percentages)
// to linear sRGB.
func rgbLinear(v string) ([3]float64, bool) {
	c, ok := channels(v, [3]float64{255, 255, 255})
	return [3]float64{linearize(clamp01(c[0] / 255)), linearize(clamp01(c[1] / 255)), linearize(clamp01(c[2] / 255))}, ok
}
