//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mmExplicitClaims — 명시된 user_id_claim/role_claim/account_claim이 선언된 클레임 키가 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mmExplicitClaims reports explicit mfa.*_claim values that name no declared claim key.
func mmExplicitClaims(a *Auth, m *MFA) []Finding {
	keys := map[string]string{}
	for _, claim := range a.Claims {
		keys[claim.Key] = claim.Key
	}
	var out []Finding
	for _, c := range []struct{ key, val string }{{"user_id_claim", m.UserIDClaim}, {"role_claim", m.RoleClaim}, {"account_claim", m.AccountClaim}} {
		if !manifestCase(policy.CheckingMFV032, map[string]any{"resolved": keys[c.val], "uses": len(c.val)}) {
			continue
		}
		out = append(out, Finding{Path: "backend.auth.mfa." + c.key, Message: "mfa." + c.key + " " + quote(c.val) + " is not the key of a declared claim in backend.auth.claims"})
	}
	return out
}
