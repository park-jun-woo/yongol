//ff:func feature=style type=util control=iteration dimension=1
//ff:what channels — 불투명 색 함수의 세 인자를 각자의 만점(퍼센트 기준)으로 수로 바꾼다
package style

// channels parses the three channels of an opaque color function, each
// percentage taken against its own full value. ok is false for a
// translucent color or a malformed argument.
func channels(v string, full [3]float64) ([3]float64, bool) {
	args, opaque, ok := funcArgs(v)
	if !ok || !opaque {
		return [3]float64{}, false
	}
	var out [3]float64
	for i, a := range args {
		n, okN := channel(a, full[i])
		if !okN {
			return [3]float64{}, false
		}
		out[i] = n
	}
	return out, true
}
