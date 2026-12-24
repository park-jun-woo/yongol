//ff:func feature=cli type=test-helper control=sequence
//ff:what trioJoin — /ws에 접속해 방에 들어가고(Join) 연결 id를 돌려준다. 답의 correlation과 who가 맞아야 한다
package cli_test

import (
	"crypto/tls"
	"testing"
)

// trioJoin opens a connection that must be accepted, joins a room and
// returns the connection id of the answer, whose who must be who.
func trioJoin(t *testing.T, addr string, conf *tls.Config, token string, who any) (*trioPeer, string) {
	t.Helper()
	p, status, err := trioDial(t, addr, conf, token)
	if p == nil {
		t.Fatalf("ws %s: status %d, %v", addr, status, err)
	}
	p.send(t, wsText, `{"type":"join","id":"j-1","room_name":"lobby"}`)
	got := p.hear(t)
	id, _ := got["connection"].(string)
	if len(got) != 5 || got["type"] != "joined" || got["re"] != "j-1" || got["room_name"] != "lobby" || got["who"] != who || id == "" {
		t.Fatalf("joined: %v, want who %v", got, who)
	}
	return p, id
}
