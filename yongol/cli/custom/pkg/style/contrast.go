//ff:func feature=style type=util control=sequence
//ff:what contrast — 선형 sRGB 두 색의 WCAG 2.x 대비(밝은 쪽+0.05)/(어두운 쪽+0.05)
package style

// contrast returns the WCAG 2.x contrast ratio of two linear sRGB colors.
func contrast(a, b [3]float64) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
