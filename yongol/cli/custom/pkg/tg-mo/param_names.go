//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what paramNames — 매개변수 이름들(쓴 그대로 목록과 squash 꼴 집합)
package tgmo

// paramNames returns the names of ps as written, and their squashed set.
func paramNames(ps []queryParam) ([]string, map[string]bool) {
	names := make([]string, 0, len(ps))
	set := map[string]bool{}
	for _, p := range ps {
		names = append(names, p.Name)
		set[squash(p.Name)] = true
	}
	return names, set
}
