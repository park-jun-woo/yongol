//ff:func feature=manifest type=rule control=sequence
//ff:what ma02AuthType — auth.type이 jwt가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// ma02AuthType finds an auth.type other than jwt.
func ma02AuthType(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil || !manifestCase(policy.CheckingMFV007, map[string]any{"authType": a.Type}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.type", Message: "auth.type " + quote(a.Type) + " is not \"jwt\""}}
}
