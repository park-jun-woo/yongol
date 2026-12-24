//ff:func feature=style type=util control=selection
//ff:what boolInt — 참이면 1, 거짓이면 0
package style

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	switch {
	case b:
		return 1
	default:
		return 0
	}
}
