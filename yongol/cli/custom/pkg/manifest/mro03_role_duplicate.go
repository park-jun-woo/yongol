//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mro03RoleDuplicate — 루트 roles에 같은 역할 id가 두 번 나온다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mro03RoleDuplicate finds a role id declared again under the root roles;
// the later entry is reported. An empty id is MFV-072.
func mro03RoleDuplicate(in *input) []Finding {
	var out []Finding
	first := map[string]int{}
	for i, r := range in.m.Roles {
		if manifestCase(policy.CheckingMFV073, map[string]any{"previous": first, "id": r.ID}) {
			f := first[r.ID]
			out = append(out, Finding{Path: "roles[" + strconv.Itoa(i) + "].id", Message: "role id " + quote(r.ID) + " is declared twice (first at roles[" + strconv.Itoa(f) + "])"})
			continue
		}
		first[r.ID] = i
	}
	return out
}
