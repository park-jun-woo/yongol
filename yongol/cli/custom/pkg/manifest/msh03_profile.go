//ff:func feature=manifest type=rule control=sequence
//ff:what msh03Profile — security_headers.profile이 production/dev/api가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// msh03Profile finds a profile that is not production, dev or api.
func msh03Profile(in *input) []Finding {
	sh := in.m.Backend.SecurityHeaders
	if sh == nil || !manifestCase(policy.CheckingMFV038, map[string]any{"profile": sh.Profile}) {
		return nil
	}
	return []Finding{{Path: "backend.security_headers.profile", Message: "security_headers.profile " + quote(sh.Profile) + " must be production, dev or api"}}
}
