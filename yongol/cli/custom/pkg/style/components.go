//ff:func feature=style type=util control=iteration dimension=1
//ff:what components — Set의 컴포넌트 클래스 전부(원문 순)
package style

// components returns every component class of the set's sheet in source
// order.
func components(set *Set) []Component {
	var out []Component
	for _, s := range sheets(set) {
		out = append(out, s.Components...)
	}
	return out
}
