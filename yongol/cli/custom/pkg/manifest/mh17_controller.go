//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mh17Controller — backend.controller는 생략하거나 openapi 또는 opencli로, 여럿이면 서로 다른 둘 이상의 목록으로 선언한다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh17Controller finds a backend.controller that names no known contract:
// a string that is not one of contractKinds, or in a list an unknown or
// repeated name. A list of fewer than two is found too: one contract is
// written as a string.
func mh17Controller(in *input) []Finding {
	list := in.m.Backend.ControllerList
	if list == nil {
		return mhControllerName(in)
	}
	var out []Finding
	if len(list) < 2 {
		out = append(out, Finding{Path: "backend.controller", Message: "backend.controller is a list of fewer than two contracts; write one contract as a string"})
	}
	kinds := contractKinds()
	for i, name := range list {
		if manifestCase(policy.CheckingMFV075, map[string]any{"controller": name, "kinds": kinds, "previous": list[:i]}) {
			continue
		}
		out = append(out, mhControllerItem(i, name))
	}
	return out
}
