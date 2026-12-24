//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioBearerKey — HTTP op은 키를 Bearer로, 같은 프로젝트의 ws 서버는 키 헤더로 받는다: 서로의 자리에 온 키는 읽지 않고, ws의 판정은 전과 같다
package cli_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestTrioBearerKey(t *testing.T) {
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	pki := newTrioPKI(t)
	// No database answers there: a key that has to be looked up is 503.
	s := startTrio(t, "bearer keys", "./cmd", nil, append(pki.env, "DATABASE_URL=postgres://nobody@127.0.0.1:1/none?sslmode=disable"))
	key := "trio_" + strings.Repeat("0a", 32)
	for name, c := range map[string]struct {
		key, token string // X-API-Key (every row sends it) and Authorization
		http, ws   int
	}{
		"key as bearer":       {"", key, 503, 401},
		"short key as bearer": {"", key[:60], 401, 401},
		"key in the header":   {key, "", 401, 503},
		"beside a token":      {key, s.member, 200, 503},
		"bad beside a token":  {"x", s.member, 200, 401},
	} {
		if status, body := keyStatus(t, "http://"+s.http+"/hello/kim", nil, c.key, c.token); status != c.http {
			t.Errorf("HTTP %s: %d %s, want %d", name, status, body, c.http)
		}
		if status, body := keyStatus(t, "https://"+s.ws+"/ws", pki.good, c.key, c.token); status != c.ws {
			t.Errorf("ws %s: %d %s, want %d", name, status, body, c.ws)
		}
	}
	trioJoin(t, s.ws, pki.none, s.member, "127.0.0.1")
	trioJoin(t, s.ws, pki.good, "", "127.0.0.1")
	// Without the key header a key is no token.
	if p, status, err := trioDial(t, s.ws, pki.none, key); p != nil || status != 401 {
		t.Errorf("ws with a key as bearer: %d, %v", status, err)
	}
}
