//ff:func feature=style type=util control=selection
//ff:what charDelta — 글자가 괄호 깊이를 얼마나 바꾸는가([ ( +1, ] ) -1)
package style

// charDelta is +1 for "[" and "(", -1 for "]" and ")", 0 otherwise.
func charDelta(c byte) int {
	switch c {
	case '[', '(':
		return 1
	case ']', ')':
		return -1
	default:
		return 0
	}
}
