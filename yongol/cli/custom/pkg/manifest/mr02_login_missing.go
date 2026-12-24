//ff:func feature=manifest type=rule control=sequence
//ff:what mr02LoginMissing — rate_limit에 Login 키가 없으면 발견(비어 있어도 낸다)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mr02LoginMissing reports a backend.rate_limit without a Login entry (MFV-024).
func mr02LoginMissing(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV024, map[string]any{"operations": sortedKeys(in.m.Backend.RateLimit)}) {
		return nil
	}
	return []Finding{{Path: "backend.rate_limit", Message: "backend.rate_limit has no Login entry; the login operation must be rate limited"}}
}
