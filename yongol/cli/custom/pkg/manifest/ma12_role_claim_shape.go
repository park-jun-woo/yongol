//ff:func feature=manifest type=rule control=sequence
//ff:what ma12RoleClaimShape — Role 클레임이 string이 아니거나 Roles 클레임이 []string이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma12RoleClaimShape finds a Role claim whose type is not string, or a Roles
// claim whose type is not []string. An empty type is MFV-013's finding.
func ma12RoleClaimShape(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	var out []Finding
	if c := a.Claims["Role"]; manifestCase(policy.CheckingMFV017, map[string]any{"pair": "Role=" + c.Type, "claimType": c.Type}) {
		out = append(out, Finding{Path: "backend.auth.claims.Role", Message: "claim Role has type " + quote(c.Type) + "; it must be \"string\""})
	}
	if c := a.Claims["Roles"]; manifestCase(policy.CheckingMFV017, map[string]any{"pair": "Roles=" + c.Type, "claimType": c.Type}) {
		out = append(out, Finding{Path: "backend.auth.claims.Roles", Message: "claim Roles has type " + quote(c.Type) + "; it must be \"[]string\""})
	}
	return out
}
