//ff:func feature=manifest type=rule control=sequence
//ff:what mm05Claims — 2FA가 읽을 클레임 키(사용자 키, 역할 키)를 못 정하거나 명시 값이 틀리면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mm05Claims reports unresolvable or unknown 2FA claim keys (MFV-032).
func mm05Claims(in *input) []Finding {
	m := mmBlock(in)
	if m == nil {
		return nil
	}
	var out []Finding
	if manifestCase(policy.CheckingMFV032, map[string]any{"resolved": in.e.MFAClaims.UserID, "uses": 1}) {
		out = append(out, Finding{Path: "backend.auth.mfa.user_id_claim", Message: "2FA cannot resolve the user key claim; declare an ID claim or set mfa.user_id_claim"})
	}
	if manifestCase(policy.CheckingMFV032, map[string]any{"resolved": in.e.MFAClaims.Role, "uses": len(m.RequiredRoles)}) {
		out = append(out, Finding{Path: "backend.auth.mfa.role_claim", Message: "mfa.required_roles is set but no role claim resolves; declare a Role or Roles claim or set mfa.role_claim"})
	}
	return append(out, mmExplicitClaims(in.m.Backend.Auth, m)...)
}
