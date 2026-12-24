//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what md14AppRoles — <app>.roles가 빈 목록이거나, 같은 역할을 두 번 적었거나, 루트 roles에도 예약 역할에도 없는 역할을 적었다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md14AppRoles finds an app roles list that is written but empty, an
// entry repeated in it, and an entry that is neither declared under the
// root roles nor reserved (roleNames). Without the key the app takes any
// role.
func md14AppRoles(in *input) []Finding {
	available := roleNames(in.m)
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		a := mdApp(in.m.Apps[n])
		if a.Roles == nil {
			continue
		}
		seen := map[string]bool{}
		// An explicitly empty list has one observation at the list itself.
		for i := range max(1, len(a.Roles)) {
			var r string
			if len(a.Roles) > 0 {
				r = a.Roles[i]
			}
			at := n + ".roles[" + strconv.Itoa(i) + "]"
			if !manifestCase(policy.CheckingMFV074, map[string]any{"roles": a.Roles, "available": available, "previous": seen, "role": r}) {
				if len(a.Roles) == 0 {
					out = append(out, Finding{Path: n + ".roles", Message: "app " + quote(n) + " roles is an empty list; list the roles allowed in the app or remove the key to allow any role"})
					continue
				}
				if seen[r] {
					out = append(out, Finding{Path: at, Message: "app " + quote(n) + " lists role " + quote(r) + " twice"})
				} else {
					out = append(out, Finding{Path: at, Message: "app " + quote(n) + " role " + quote(r) + " is not declared under roles and is not guest, signed or admin"})
				}
			}
			seen[r] = true
		}
	}
	return out
}
