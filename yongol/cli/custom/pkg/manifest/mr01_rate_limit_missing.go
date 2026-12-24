//ff:func feature=manifest type=rule control=sequence
//ff:what mr01RateLimitMissing — backend.rate_limit이 비었으면 발견(auth 유무는 보지 않는다)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mr01RateLimitMissing reports an empty backend.rate_limit (MFV-023).
func mr01RateLimitMissing(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV023, map[string]any{"entries": len(in.m.Backend.RateLimit)}) {
		return nil
	}
	return []Finding{{Path: "backend.rate_limit", Message: "backend.rate_limit is empty; add at least a Login entry to throttle brute-force attempts"}}
}
