//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what roleSet — 프로젝트 역할 어휘(루트 roles + 예약 역할 guest·signed·admin)
package stmf

import "github.com/park-jun-woo/yongol/pkg/manifest"

// roleSet returns the roles of the project: the ids under the root roles
// and the reserved roles every project has (guest, signed, admin; see
// pkg/manifest GRAMMAR.md, roles).
func roleSet(m *manifest.Manifest) map[string]bool {
	out := map[string]bool{"guest": true, "signed": true, "admin": true}
	for _, r := range m.Roles {
		out[r.ID] = true
	}
	return out
}
