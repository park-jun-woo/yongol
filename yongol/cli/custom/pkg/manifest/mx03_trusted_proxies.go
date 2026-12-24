//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mx03TrustedProxies — trusted_proxies 값이 IP도 CIDR도 아니다
package manifest

import (
	"net"
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mx03TrustedProxies finds trusted_proxies entries that are neither an IP nor a CIDR.
func mx03TrustedProxies(in *input) []Finding {
	h := in.m.Backend.HTTP
	if h == nil {
		return nil
	}
	var out []Finding
	for i, p := range h.TrustedProxies {
		if _, _, err := net.ParseCIDR(p); !manifestCase(policy.CheckingMFV035, map[string]any{"ip": net.ParseIP(p) != nil, "cidr": err == nil}) {
			continue
		}
		out = append(out, Finding{Path: "backend.http.trusted_proxies[" + strconv.Itoa(i) + "]", Message: "trusted proxy " + quote(p) + " is neither an IP address nor a CIDR"})
	}
	return out
}
