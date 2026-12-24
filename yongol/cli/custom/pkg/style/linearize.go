//ff:func feature=style type=util control=selection
//ff:what linearize — 감마 sRGB 성분(0~1)을 선형으로
package style

import "math"

// linearize converts one gamma-encoded sRGB component in [0, 1] to linear
// light (IEC 61966-2-1).
func linearize(v float64) float64 {
	switch {
	case v <= 0.04045:
		return v / 12.92
	default:
		return math.Pow((v+0.055)/1.055, 2.4)
	}
}
