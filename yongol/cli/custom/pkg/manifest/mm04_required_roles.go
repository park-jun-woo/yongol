//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mm04RequiredRoles — required_roles 값이 옛 "*"이거나 guest이거나 역할 id 꼴이 아니거나 루트 roles에 없는 역할이면 발견
package manifest

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mm04RequiredRoles reports required_roles entries that cannot name a
// role: the old "*" (now signed), guest, not a role id, or a role that is
// neither declared under the root roles nor signed or admin (MFV-031).
func mm04RequiredRoles(in *input) []Finding {
	m := mmBlock(in)
	if m == nil {
		return nil
	}
	var out []Finding
	roles := roleNames(in.m)
	for i, r := range m.RequiredRoles {
		if manifestCase(policy.CheckingMFV031, map[string]any{"role": r, "roles": roles}) {
			continue
		}
		msg := requiredRoleProblem(r)
		if msg == "" {
			msg = "mfa.required_roles entry " + quote(r) + " is not declared under roles and is not signed or admin"
		}
		out = append(out, Finding{Path: "backend.auth.mfa.required_roles[" + strconv.Itoa(i) + "]", Message: msg})
	}
	return out
}
