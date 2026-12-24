//ff:func feature=manifest type=rule control=sequence
//ff:what ma16SameSite — cookie.same_site가 Lax/Strict/None이 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma16SameSite reports a declared same_site other than Lax, Strict or
// None, case-sensitive (MFV-018).
func ma16SameSite(in *input) []Finding {
	a := maAuth(in)
	if a == nil || a.Cookie == nil || !manifestCase(policy.CheckingMFV018, map[string]any{"sameSite": a.Cookie.SameSite}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.cookie.same_site", Message: "same_site " + quote(a.Cookie.SameSite) + " must be exactly Lax, Strict or None; the generated server turns other values into Lax"}}
}
