//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what readNames — 업무가 보는 request·query 읽기의 이름들, 루트를 통째로 읽으면 참
package oatg

// readNames returns the names of the reads among uses that e sees
// (seesUse), and true when one of them reads a whole root (every input is
// then read).
func readNames(e endpoint, uses []use) ([]string, bool) {
	var out []string
	for _, u := range uses {
		if !seesUse(e, u) {
			continue
		}
		if u.Name == "" {
			return nil, true
		}
		out = append(out, u.Name)
	}
	return out, false
}
