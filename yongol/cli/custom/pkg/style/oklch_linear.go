//ff:func feature=style type=util control=sequence
//ff:what oklchLinear — oklch()를 OKLab을 거쳐 선형 sRGB로(색역 밖은 0~1로 자른다)
package style

import "math"

// oklchLinear converts an opaque oklch() color (Tailwind v4's default
// palette form) to linear sRGB through OKLab (Björn Ottosson's matrices),
// clipping out-of-gamut channels. L is 0-1 or a percentage, C a number or
// a percentage of 0.4, H in degrees.
func oklchLinear(v string) ([3]float64, bool) {
	c, ok := channels(v, [3]float64{1, 0.4, 360})
	h := c[2] * math.Pi / 180
	a, b := c[1]*math.Cos(h), c[1]*math.Sin(h)
	l := math.Pow(c[0]+0.3963377774*a+0.2158037573*b, 3)
	m := math.Pow(c[0]-0.1055613458*a-0.0638541728*b, 3)
	s := math.Pow(c[0]-0.0894841775*a-1.2914855480*b, 3)
	return [3]float64{
		clamp01(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		clamp01(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		clamp01(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}, ok
}
