//ff:func feature=manifest type=rule control=sequence
//ff:what ma05AuthModeEnum — auth.mode가 cookie/bearer/hybrid가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma05AuthModeEnum finds an auth.mode outside cookie, bearer and hybrid.
func ma05AuthModeEnum(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV010, map[string]any{"mode": a.Mode}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.mode", Message: "auth.mode " + quote(a.Mode) + " must be \"cookie\", \"bearer\" or \"hybrid\""}}
}
