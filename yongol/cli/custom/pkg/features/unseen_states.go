//ff:func feature=features type=util control=iteration dimension=1
//ff:what unseenStates — 이름 목록에서 아직 보지 않은 것만 골라 본 것으로 표시하고 돌려준다
package features

// unseenStates returns the names not yet in seen, in order, and marks them
// seen.
func unseenStates(names []string, seen map[string]bool) []string {
	var out []string
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}
