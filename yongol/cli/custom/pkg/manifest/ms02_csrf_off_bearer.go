//ff:func feature=manifest type=rule control=sequence
//ff:what ms02CSRFOffBearer — csrf.enabled: false 명시를 발견(bearer 여부는 그래프)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ms02CSRFOffBearer reports an explicit csrf.enabled: false (MFL-007). The
// exemption when cookies are used is the graph's (X-COOKIE).
func ms02CSRFOffBearer(in *input) []Finding {
	if !manifestCase(policy.CheckingMFL007, map[string]any{"enabled": csrfSetting(in)}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.csrf.enabled", Message: "bearer build with csrf disabled loses the runtime CSRF gate (BACKEND_AUTH_MODE)"}}
}
