//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioAPIKey — API 키를 받는 HTTP op과 ws 접속: 키 헤더가 있으면 키만으로 판정한다. 꼴이 틀리면 맞는 토큰·인증서가 있어도 401, DB에 닿지 못하면 503, 키가 없으면 전과 같다
package cli_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestTrioAPIKey(t *testing.T) {
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	pki := newTrioPKI(t)
	// No database answers there: a key that has to be looked up is 503.
	s := startTrio(t, "API keys", "./cmd", nil, append(pki.env, "DATABASE_URL=postgres://nobody@127.0.0.1:1/none?sslmode=disable"))

	const refused = `{"code":"unauthorized","error":"Unauthorized"}`
	random := strings.Repeat("0a", 32)
	for name, c := range map[string]struct {
		key, token string
		status     int
		body       string
	}{
		"empty":           {"", s.member, 401, refused},
		"another prefix":  {"shop_" + random, s.member, 401, refused},
		"too short":       {"trio_" + random[1:], s.member, 401, refused},
		"upper case":      {"trio_" + strings.ToUpper(random), s.member, 401, refused},
		"no database":     {"trio_" + random, "", 503, ""},
		"beside a token":  {"trio_" + random, s.member, 503, ""},
		"a token as key":  {s.member, "", 401, refused},
		"malformed alone": {"x", "", 401, refused},
	} {
		if status, body := keyStatus(t, "http://"+s.http+"/hello/kim", nil, c.key, c.token); status != c.status || body != c.body {
			t.Errorf("HTTP %s: %d %s, want %d %s", name, status, body, c.status, c.body)
		}
		// The certificate is an alternative too, and does not count either.
		if status, body := keyStatus(t, "https://"+s.ws+"/ws", pki.good, c.key, c.token); status != c.status || body != c.body {
			t.Errorf("ws %s: %d %s, want %d %s", name, status, body, c.status, c.body)
		}
	}

	// Heard takes no key: it does not read the header.
	if status, _ := keyStatus(t, "http://"+s.http+"/heard", nil, "x", s.member); status != 200 {
		t.Errorf("an op without the scheme: %d, want 200", status)
	}
	if status, _ := keyStatus(t, "http://"+s.http+"/heard", nil, "trio_"+random, ""); status != 401 {
		t.Errorf("a key for an op without the scheme: %d, want 401", status)
	}
	s.request(t, nil, s.member, "GET /hello/kim", "", `200 {"hello":"kim"}`)
	trioJoin(t, s.ws, pki.none, s.member, "127.0.0.1")
	trioJoin(t, s.ws, pki.good, "", "127.0.0.1")
	if p, status, err := trioDial(t, s.ws, pki.none, ""); p != nil || status != 401 {
		t.Errorf("ws without credentials: %d, %v", status, err)
	}
}
