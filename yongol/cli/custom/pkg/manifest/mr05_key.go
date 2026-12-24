//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mr05Key — rate_limit 항목의 key가 비지 않았고 ip가 아니면 발견(R-8)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mr05Key reports rate_limit entries whose key is set and not "ip" (MFV-027, R-8).
func mr05Key(in *input) []Finding {
	var out []Finding
	for _, op := range sortedKeys(in.m.Backend.RateLimit) {
		k := mrEntry(in.m.Backend.RateLimit[op]).Key
		if !manifestCase(policy.CheckingMFV027, map[string]any{"key": k}) {
			continue
		}
		out = append(out, Finding{Path: "backend.rate_limit." + op + ".key", Message: "rate_limit " + quote(op) + " key " + quote(k) + " is not supported; the generated limiter only knows \"ip\""})
	}
	return out
}
