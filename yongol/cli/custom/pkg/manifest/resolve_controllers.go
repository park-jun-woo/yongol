//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what resolveControllers — 선언한 계약 종류를 정해진 순서로. 아는 이름이 없으면 기본값 openapi 하나
package manifest

import "slices"

// resolveControllers lists the contract kinds b declares, in table order
// and once each. Names MFV-075 rejects are left out; when none is left
// the default, openapi, stands.
func resolveControllers(b Backend) []string {
	names := b.ControllerList
	if names == nil {
		names = []string{b.Controller}
	}
	var out []string
	for _, kind := range contractKinds() {
		if slices.Contains(names, kind) {
			out = append(out, kind)
		}
	}
	if len(out) == 0 {
		return []string{ControllerOpenAPI}
	}
	return out
}
