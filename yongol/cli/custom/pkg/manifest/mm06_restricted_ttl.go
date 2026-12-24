//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mm06RestrictedTTL — 선언된 mfa pending_ttl·setup_ttl이 15분을 넘으면 발견
package manifest

import (
	"time"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mm06RestrictedTTL reports declared mfa_pending/mfa_setup lifetimes over 15
// minutes (MFL-009). It reads the declaration so a disabled block is still seen;
// the graph exempts it (X-MFA-OFF). Defaults are at most 15 minutes.
func mm06RestrictedTTL(in *input) []Finding {
	m := mmBlock(in)
	if m == nil {
		return nil
	}
	var out []Finding
	for _, d := range []struct{ key, val string }{{"pending_ttl", m.PendingTTL}, {"setup_ttl", m.SetupTTL}} {
		t, err := time.ParseDuration(d.val)
		if !manifestCase(policy.CheckingMFL009, map[string]any{"seconds": t.Seconds(), "parsed": err == nil}) {
			continue
		}
		out = append(out, Finding{Path: "backend.auth.mfa." + d.key, Message: "mfa." + d.key + " " + quote(d.val) + " exceeds 15m; restricted tokens should be short-lived"})
	}
	return out
}
