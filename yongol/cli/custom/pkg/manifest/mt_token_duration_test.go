//ff:func feature=manifest type=test control=sequence
//ff:what mtTokenDuration — 종류가 있으면 파싱한 수명과 경로, 없거나 파싱 실패면 ok 거짓
package manifest

import (
	"testing"
	"time"
)

func TestMtTokenDuration(t *testing.T) {
	in := &input{e: &Effective{Tokens: []Token{
		{Kind: TokenAccess, TTL: "15m", Path: "backend.auth.access_token_ttl"},
		{Kind: TokenRefresh, TTL: "7d", Path: "backend.auth.refresh_token_ttl"},
	}}}
	if d, p, ok := mtTokenDuration(in, TokenAccess); !ok || d != 15*time.Minute || p != "backend.auth.access_token_ttl" {
		t.Errorf("access: got %v %q %v", d, p, ok)
	}
	if _, p, ok := mtTokenDuration(in, TokenRefresh); ok || p != "backend.auth.refresh_token_ttl" {
		t.Errorf("refresh 7d (R-46): got %q %v, want unparsed", p, ok)
	}
	if _, _, ok := mtTokenDuration(in, TokenMFASetup); ok {
		t.Error("absent kind: want ok false")
	}
}
