//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioNoCommand — 명령이 없는 [openapi, asyncapi]는 cmd/main.go가 HTTP와 wss를 띄운다: 토큰이나 인증서 하나면 되고, 둘 다 없으면 업그레이드 전에 401
package cli_test

import (
	"crypto/tls"
	"testing"
)

func TestTrioNoCommand(t *testing.T) {
	pki := newTrioPKI(t)
	s := startTrio(t, "no command", "./cmd", nil, pki.env)

	s.request(t, nil, s.member, "GET /hello/kim", "", `200 {"hello":"kim"}`)
	s.request(t, nil, "", "GET /hello/kim", "", "401")
	for _, c := range []struct {
		name   string
		conf   *tls.Config
		token  string
		status int // 0: the TLS handshake fails
	}{
		{"nothing", pki.none, "", 401},
		{"a wrong token", pki.none, "nonsense", 401},
		{"a certificate of another CA", pki.foreign, "", 0},
		{"TLS 1.2", pki.old, s.member, 0},
	} {
		p, status, err := trioDial(t, s.ws, c.conf, c.token)
		if p != nil || status != c.status || (err != nil) != (c.status == 0) {
			t.Errorf("wss with %s: status %d, %v, want %d", c.name, status, err, c.status)
		}
	}

	a, id := trioJoin(t, s.ws, pki.none, s.member, "127.0.0.1")
	b, _ := trioJoin(t, s.ws, pki.good, "", "127.0.0.1")
	s.request(t, nil, s.member, "POST /tell", `{"body":"psst"}`, `200 {"told":"psst"}`)
	s.request(t, nil, s.member, "GET /heard", "", `200 {"count":1}`)
	s.push(t, nil, a, b, id)
	busy, _ := trioJoin(t, s.ws, pki.good, "", "127.0.0.1")
	s.drain(t, busy, b)
}
