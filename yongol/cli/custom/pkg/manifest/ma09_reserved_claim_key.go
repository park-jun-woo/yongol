//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what ma09ReservedClaimKey — 클레임 키가 런타임 예약 클레임이다
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// ma09ReservedClaimKey finds claim keys the runtime owns (typ, jti, iat, exp, nbf; amr with two-factor login on), ignoring case.
func ma09ReservedClaimKey(in *input) []Finding {
	a := in.m.Backend.Auth
	if a == nil {
		return nil
	}
	var out []Finding
	for _, field := range sortedKeys(a.Claims) {
		key := a.Claims[field].Key
		if manifestCase(policy.CheckingMFV014, map[string]any{"key": strings.ToLower(key)}) {
			out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim key " + quote(key) + " is reserved by the runtime (typ, jti, iat, exp, nbf)"})
		}
		if in.e.MFA && strings.ToLower(key) == "amr" {
			out = append(out, Finding{Path: "backend.auth.claims." + field, Message: "claim key " + quote(key) + " is reserved with two-factor login (backend.auth.mfa): it marks a finished login"})
		}
	}
	return out
}
