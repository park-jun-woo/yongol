//ff:func feature=manifest type=rule control=sequence
//ff:what mr06NoTrustedProxy — rate_limit 항목이 있으면 발견 하나(신뢰 프록시 여부는 그래프 면제)
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mr06NoTrustedProxy reports once when rate_limit has entries (MFL-008). The
// trusted_proxies exemption (X-PROXY) is applied by the graph.
func mr06NoTrustedProxy(in *input) []Finding {
	names := sortedKeys(in.m.Backend.RateLimit)
	if !manifestCase(policy.CheckingMFL008, map[string]any{"operations": names}) {
		return nil
	}
	return []Finding{{Path: "backend.rate_limit", Message: "rate_limit entries (" + strings.Join(names, ", ") + ") are keyed by client IP but backend.http.trusted_proxies is not declared; behind a proxy all clients share one key"}}
}
