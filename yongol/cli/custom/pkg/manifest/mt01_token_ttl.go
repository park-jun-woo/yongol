//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mt01TokenTTL — 선언된 access/refresh 수명이 양수 Go duration이 아니면 발견
package manifest

import (
	"time"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mt01TokenTTL reports a declared access/refresh TTL that is not a positive
// Go duration, such as "7d" (MFV-021, R-46).
func mt01TokenTTL(in *input) []Finding {
	a := maAuth(in)
	if a == nil {
		return nil
	}
	var out []Finding
	for _, c := range []struct{ path, val string }{
		{"backend.auth.session_ttl", a.SessionTTL},
		{"backend.auth.access_token_ttl", a.AccessTokenTTL},
		{"backend.auth.refresh_token_ttl", a.RefreshTokenTTL},
	} {
		if parsed, _ := time.ParseDuration(c.val); manifestCase(policy.CheckingMFV021, map[string]any{"nanos": int64(parsed), "duration": c.val}) {
			out = append(out, Finding{Path: c.path, Message: "token ttl " + quote(c.val) + " must be a positive Go duration such as \"15m\" or \"168h\" (\"7d\" is not one)"})
		}
	}
	return out
}
