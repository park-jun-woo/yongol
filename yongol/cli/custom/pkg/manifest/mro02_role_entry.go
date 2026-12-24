//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mro02RoleEntry — 루트 roles 항목의 id가 비었거나 snake_case가 아니거나, desc가 비었다
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mro02RoleEntry finds a root roles entry whose id is empty or not
// snake_case (a lower-case letter, then a-z, 0-9 and _), or whose desc is
// empty: a role is one decision with one description.
func mro02RoleEntry(in *input) []Finding {
	var out []Finding
	for i, r := range in.m.Roles {
		at := "roles[" + strconv.Itoa(i) + "]"
		if !manifestCase(policy.CheckingMFV072, map[string]any{"field": "id:" + r.ID}) {
			out = append(out, Finding{Path: at + ".id", Message: "role id " + quote(r.ID) + " is not snake_case (a lower-case letter, then a-z, 0-9, _)"})
		}
		if !manifestCase(policy.CheckingMFV072, map[string]any{"field": "desc:" + r.Desc}) {
			out = append(out, Finding{Path: at + ".desc", Message: "role " + quote(r.ID) + " has no desc; say who has the role"})
		}
	}
	return out
}
