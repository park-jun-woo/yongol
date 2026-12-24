//ff:func feature=generate type=util control=iteration dimension=1
//ff:what mfaRoleClaims — 필수 역할을 찾을 클레임(role_claim을 적었으면 그것, 아니면 선언한 Role·Roles 모두)
package generate

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// mfaRoleClaims returns the claims that may hold a role of
// mfa.required_roles: role_claim alone when it is set, else every declared
// one of Role and Roles, so a role in either is enough to require 2FA.
func mfaRoleClaims(a *manifest.Auth) []claimData {
	if a.MFA.RoleClaim != "" {
		return []claimData{{Key: a.MFA.RoleClaim, Kebab: kebabName(a.MFA.RoleClaim)}}
	}
	var out []claimData
	for _, field := range []string{"Role", "Roles"} {
		if c := (claimData{Key: a.Claims[field].Key, Kebab: kebabName(a.Claims[field].Key)}); c.Key != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
