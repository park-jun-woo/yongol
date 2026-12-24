//ff:func feature=hurl type=util control=sequence
//ff:what editCost — 두 글자가 다르면 1, 같으면 0
package hurl

// editCost is the substitution cost of x for y.
func editCost(x, y rune) int {
	if x == y {
		return 0
	}
	return 1
}
