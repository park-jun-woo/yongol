//ff:func feature=manifest type=rule control=sequence
//ff:what mro01RolesMissing — 루트 roles 키가 없다(예약 역할만 쓰면 roles: [])
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mro01RolesMissing finds a manifest without the root roles key. The
// roles users can have are a business decision, so they are never
// assumed: a project that uses only guest, signed and admin writes
// roles: []. A key written without a value reads as missing.
func mro01RolesMissing(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV071, map[string]any{"declared": in.m.Roles != nil}) {
		return nil
	}
	return []Finding{{Path: "roles", Message: "manifest.yaml does not declare roles; list the roles users can have (id, desc), or write roles: [] when only guest, signed and admin are used"}}
}
