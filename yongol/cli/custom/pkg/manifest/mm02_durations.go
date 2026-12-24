//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mm02Durations — mfa.pending_ttl·setup_ttl·lockout 중 선언된 값이 양수 duration이 아니면 발견
package manifest

import (
	"time"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mm02Durations reports declared mfa durations that are not positive Go durations (MFV-029).
func mm02Durations(in *input) []Finding {
	m := mmBlock(in)
	if m == nil {
		return nil
	}
	var out []Finding
	for _, d := range []struct{ key, val string }{{"pending_ttl", m.PendingTTL}, {"setup_ttl", m.SetupTTL}, {"lockout", m.Lockout}} {
		if parsed, _ := time.ParseDuration(d.val); !manifestCase(policy.CheckingMFV029, map[string]any{"nanos": int64(parsed), "duration": d.val}) {
			continue
		}
		out = append(out, Finding{Path: "backend.auth.mfa." + d.key, Message: "mfa." + d.key + " " + quote(d.val) + " must be a positive Go duration such as \"5m\""})
	}
	return out
}
