//ff:func feature=manifest type=rule control=sequence
//ff:what ma07ClaimsEmpty — auth.claims가 비었다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma07ClaimsEmpty finds an auth without claims.
func ma07ClaimsEmpty(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV012, map[string]any{"claimCount": len(a.Claims)}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.claims", Message: "auth.claims is empty; the token needs at least one claim"}}
}
