//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mr04Period — rate_limit 항목의 period가 양수 Go duration이 아니면 발견
package manifest

import (
	"time"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mr04Period reports rate_limit entries whose period is not a positive Go duration (MFV-026).
func mr04Period(in *input) []Finding {
	var out []Finding
	for _, op := range sortedKeys(in.m.Backend.RateLimit) {
		p := mrEntry(in.m.Backend.RateLimit[op]).Period
		if d, _ := time.ParseDuration(p); !manifestCase(policy.CheckingMFV026, map[string]any{"nanos": int64(d)}) {
			continue
		}
		out = append(out, Finding{Path: "backend.rate_limit." + op + ".period", Message: "rate_limit " + quote(op) + " period " + quote(p) + " must be a positive Go duration such as \"1m\""})
	}
	return out
}
