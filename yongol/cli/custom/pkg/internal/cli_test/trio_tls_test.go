//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioTLS — HTTPS와 상호 TLS의 wss: TLS 1.3만, 평문과 1.2 거절, 클라이언트 인증서 없음·다른 CA 거절, 맞으면 인증서의 URI가 업무에 닿는다
package cli_test

import (
	"crypto/tls"
	"strings"
	"testing"
)

func TestTrioTLS(t *testing.T) {
	pki := newTrioPKI(t)
	s := startTrio(t, "mutual TLS", "./cmd/hub", []string{"serve"}, pki.env)

	s.request(t, pki.none, s.member, "GET /hello/kim", "", `200 {"hello":"kim"}`)
	s.request(t, pki.none, "", "GET /hello/kim", "", "401")
	s.request(t, nil, s.member, "GET /hello/kim", "", "400") // plain HTTP: the answer of net/http
	conn, err := tls.Dial("tcp", s.http, pki.none)
	if err != nil {
		t.Fatal(err)
	}
	if v := conn.ConnectionState().Version; v != tls.VersionTLS13 {
		t.Errorf("HTTPS speaks %s", tls.VersionName(v))
	}
	conn.Close()
	if conn, err := tls.Dial("tcp", s.http, pki.old); err == nil {
		conn.Close()
		t.Error("HTTPS accepts TLS 1.2")
	}

	for name, conf := range map[string]*tls.Config{"no certificate": pki.none, "another CA": pki.foreign, "TLS 1.2": pki.old} {
		// A token does not stand in for the certificate.
		if p, status, err := trioDial(t, s.ws, conf, s.member); p != nil || err == nil {
			t.Errorf("wss with %s: status %d, want a TLS failure", name, status)
		}
	}
	if p, status, _ := trioDial(t, s.ws, nil, ""); p != nil || status != 400 && status != 0 {
		t.Errorf("plain ws: status %d", status)
	}

	a, id := trioJoin(t, s.ws, pki.good, "", "urn:trio:peer")
	b, _ := trioJoin(t, s.ws, pki.good, "", "urn:trio:peer")
	s.push(t, pki.none, a, b, id)
	busy, _ := trioJoin(t, s.ws, pki.good, "", "urn:trio:peer")
	awaitListener(t, s.ws) // connects and leaves, as a health check does
	s.drain(t, busy, b)
	if log := s.log.String(); strings.Contains(log, ": EOF") || strings.Contains(log, "TLS handshake error") || !strings.Contains(log, `"reason":"transport_error"`) {
		t.Error("expected sanitized transport errors without raw TLS messages")
	}
}
