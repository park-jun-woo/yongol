//ff:func feature=manifest type=rule control=sequence
//ff:what ma13IDClaim — 클레임이 선언됐는데 ID 필드가 없으면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma13IDClaim reports a non-empty claims map without the ID field (MFL-001).
func ma13IDClaim(in *input) []Finding {
	a := maAuth(in)
	if a == nil {
		return nil
	}
	if !manifestCase(policy.CheckingMFL001, map[string]any{"fields": sortedKeys(a.Claims)}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.claims.ID", Message: "claims has no ID field; 2FA and audit logs look up the user key in ID"}}
}
