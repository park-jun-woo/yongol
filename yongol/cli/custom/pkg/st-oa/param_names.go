//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what paramNames — operation에 적용되는 파라미터 이름 집합
package stoa

// paramNames is the set of names of the parameters that apply to o.
func paramNames(o operation) map[string]bool {
	names := map[string]bool{}
	for _, p := range opParams(o) {
		names[p.Name] = true
	}
	return names
}
