//ff:func feature=manifest type=rule control=sequence
//ff:what ms01CSRFOffCookie — csrf.enabled: false 명시를 발견(쿠키 여부는 그래프)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ms01CSRFOffCookie reports an explicit csrf.enabled: false (MFV-022). The
// exemption for builds without cookies is the graph's (X-NO-COOKIE).
func ms01CSRFOffCookie(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV022, map[string]any{"enabled": csrfSetting(in)}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.csrf.enabled", Message: "cookie transport requires CSRF defense; csrf.enabled must not be false"}}
}
