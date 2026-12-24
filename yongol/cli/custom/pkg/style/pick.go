//ff:func feature=style type=util control=selection
//ff:what pick — 조건이 참이면 a, 거짓이면 b
package style

// pick returns a when cond holds, b otherwise.
func pick(cond bool, a, b int) int {
	switch {
	case cond:
		return a
	default:
		return b
	}
}
