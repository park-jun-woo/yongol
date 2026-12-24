//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what contractKinds — backend.controller가 받는 이름을 정해진 순서로
package manifest

// contractKinds lists the names backend.controller takes, in table order.
func contractKinds() []string {
	out := make([]string, 0, len(contracts))
	for _, c := range contracts {
		out = append(out, c.Kind)
	}
	return out
}
