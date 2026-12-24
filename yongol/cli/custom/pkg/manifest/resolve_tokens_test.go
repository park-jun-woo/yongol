//ff:func feature=manifest type=test control=sequence
//ff:what resolveTokens — access·refresh 기본·재정의, 2FA가 켜지면 mfa_pending·mfa_setup
package manifest

import "testing"

func TestResolveTokens(t *testing.T) {
	ts := resolveTokens(&Auth{}, false)
	if len(ts) != 2 || ts[0].Kind != TokenAccess || ts[1].Kind != TokenRefresh {
		t.Fatalf("mfa off: want access, refresh only: %+v", ts)
	}
	if ts[0].TTL != "15m" || ts[0].Restricted || ts[0].Path != "backend.auth.access_token_ttl" {
		t.Errorf("access: %+v", ts[0])
	}
	if ts[1].TTL != "168h" || !ts[1].Restricted || ts[1].Path != "backend.auth.refresh_token_ttl" {
		t.Errorf("refresh: %+v", ts[1])
	}
	ts = resolveTokens(&Auth{AccessTokenTTL: "1m", RefreshTokenTTL: "2h"}, false)
	if ts[0].TTL != "1m" || ts[1].TTL != "2h" {
		t.Errorf("declared TTLs: %+v", ts)
	}
	ts = resolveTokens(&Auth{MFA: &MFA{}}, true)
	if len(ts) != 4 || ts[2].Kind != TokenMFAPending || ts[3].Kind != TokenMFASetup {
		t.Fatalf("mfa on: %+v", ts)
	}
	if ts[2].TTL != "5m" || !ts[2].Restricted || ts[2].Path != "backend.auth.mfa.pending_ttl" {
		t.Errorf("mfa_pending: %+v", ts[2])
	}
	if ts[3].TTL != "10m" || !ts[3].Restricted || ts[3].Path != "backend.auth.mfa.setup_ttl" {
		t.Errorf("mfa_setup: %+v", ts[3])
	}
	ts = resolveTokens(&Auth{MFA: &MFA{PendingTTL: "1m", SetupTTL: "2m"}}, true)
	if ts[2].TTL != "1m" || ts[3].TTL != "2m" {
		t.Errorf("declared mfa TTLs: %+v", ts)
	}
}
