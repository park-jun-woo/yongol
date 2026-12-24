//ff:func feature=style type=util control=sequence
//ff:what hexLinear — #rgb·#rgba·#rrggbb·#rrggbbaa를 선형 sRGB로(알파가 ff가 아니면 계산하지 않는다)
package style

import "strconv"

// hexLinear converts a lowercase hex color to linear sRGB; a hex with an
// alpha below ff is not ok.
func hexLinear(v string) ([3]float64, bool) {
	h := expandHex(v[1:])
	if len(h) == 8 && h[6:] != "ff" {
		return [3]float64{}, false
	}
	n, _ := strconv.ParseUint(h[:6], 16, 32)
	return [3]float64{linearize(float64(n>>16) / 255), linearize(float64(n>>8&0xff) / 255), linearize(float64(n&0xff) / 255)}, true
}
