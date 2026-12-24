//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestMFAServer — 2단계 로그인을 켠 생성 서버를 띄워(DB 없이) 제한 토큰과 표시 없는 필수 역할 토큰이 HTTP op와 WebSocket 업그레이드 전에 거절되는지 본다
package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMFAServer(t *testing.T) {
	specs := filepath.Join(t.TempDir(), "yongol")
	if err := os.CopyFS(specs, os.DirFS(filepath.Join("..", "..", "generate", "testdata", "mfa"))); err != nil {
		t.Fatal(err)
	}
	s := startSpecs(t, specs, false, "./cmd", nil, []string{
		"MFA_ENCRYPT_KEY=" + strings.Repeat("0a", 32), "DATABASE_URL=postgres://u@127.0.0.1:1/none?connect_timeout=1",
	})
	const who = `"iss":"example.org/shop","aud":"example.org/shop","id":7,"email":"a@b.c","role":`
	for _, c := range []struct {
		name, claims string
		http         string
		ws           int
	}{
		{"member", `"member"`, `200 {"email":"a@b.c"}`, 101},
		{"operator with the second factor", `"operator","amr":["mfa"]`, `200 {"email":"a@b.c"}`, 101},
		{"operator without it", `"operator"`, `403 {"code":"mfa_required","error":"Two-factor authentication required"}`, 401},
		{"pending", `"member","typ":"mfa_pending"`, "401", 401},
		{"setup", `"member","typ":"mfa_setup"`, "401", 401},
		{"setup of an operator", `"operator","typ":"mfa_setup"`, "401", 401},
		{"another role", `"visitor"`, "403", 403},
	} {
		token := signClaims(s.secret, who+c.claims)
		s.request(t, nil, token, "GET /me", "", c.http)
		if _, status, err := trioDial(t, s.ws, nil, token); status != c.ws {
			t.Errorf("ws, %s: status %d, %v, want %d", c.name, status, err, c.ws)
		}
	}
}
