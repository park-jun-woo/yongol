//ff:func feature=style type=util control=selection
//ff:what parseColor — 불투명한 hex·rgb()·hsl()·oklch() 색을 선형 sRGB로(그 밖은 계산하지 않는다)
package style

import "strings"

// parseColor converts an opaque hex, rgb(), hsl() or oklch() color to
// linear sRGB. Translucent colors (their contrast depends on what is
// below) and other forms are not ok.
func parseColor(v string) ([3]float64, bool) {
	v = strings.ToLower(v)
	switch {
	case hexColor.MatchString(v):
		return hexLinear(v)
	case strings.HasPrefix(v, "rgb"):
		return rgbLinear(v)
	case strings.HasPrefix(v, "hsl"):
		return hslLinear(v)
	case strings.HasPrefix(v, "oklch("):
		return oklchLinear(v)
	default:
		return [3]float64{}, false
	}
}
