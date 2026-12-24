//ff:func feature=manifest type=rule control=sequence
//ff:what ma19RoleField — frontend.auth.role_field가 선언된 클레임 필드가 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma19RoleField reports a role_field that backend.auth.claims does not
// declare; a missing auth block declares no claims at all (MFV-020).
func ma19RoleField(in *input) []Finding {
	f := in.m.Frontend
	if f == nil || f.Auth == nil {
		return nil
	}
	var fields []string
	if a := maAuth(in); a != nil {
		fields = sortedKeys(a.Claims)
	}
	if !manifestCase(policy.CheckingMFV020, map[string]any{"roleField": f.Auth.RoleField, "claims": fields}) {
		return nil
	}
	return []Finding{{Path: "frontend.auth.role_field", Message: "role_field " + quote(f.Auth.RoleField) + " is not a field declared in backend.auth.claims"}}
}
