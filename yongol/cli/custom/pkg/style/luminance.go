//ff:func feature=style type=util control=sequence
//ff:what luminance — 선형 sRGB의 WCAG 상대 휘도
package style

// luminance is the WCAG relative luminance of a linear sRGB color.
func luminance(c [3]float64) float64 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}
