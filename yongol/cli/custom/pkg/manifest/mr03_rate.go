//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mr03Rate — rate_limit 항목의 rate가 1보다 작으면 발견(nil 항목은 0)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mr03Rate reports rate_limit entries whose rate is below 1 (MFV-025).
func mr03Rate(in *input) []Finding {
	var out []Finding
	for _, op := range sortedKeys(in.m.Backend.RateLimit) {
		if !manifestCase(policy.CheckingMFV025, map[string]any{"rate": mrEntry(in.m.Backend.RateLimit[op]).Rate}) {
			continue
		}
		out = append(out, Finding{Path: "backend.rate_limit." + op + ".rate", Message: "rate_limit " + quote(op) + " must have rate of at least 1; 0 disables the limit"})
	}
	return out
}
