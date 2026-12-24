//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioMessages — asyncapi 하나뿐인 프로젝트는 cmd/main.go가 ws만 띄운다: 인증 없이 접속하고, 거절 메시지가 없으니 거절은 연결을 닫는다(4xx 1008, 5xx 1011)
package cli_test

import "testing"

func TestTrioMessages(t *testing.T) {
	s := startTrio(t, "messages only", "./cmd", nil, nil)
	for _, c := range []struct {
		message string
		code    int
		reason  string // "" is not compared
	}{
		{`{"type":"join","id":"j-1","room_name":"closed"}`, 1008, "Room is closed"},
		{`{"type":"join","id":"j-1","room_name":"broken"}`, 1011, "Room is broken"},
		{`{"type":"join","id":"j-1"}`, 1008, ""},
		{`{"type":"nothing"}`, 1008, ""},
	} {
		p, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
		p.send(t, wsText, c.message)
		if reason := p.closed(t, c.code); c.reason != "" && reason != c.reason {
			t.Errorf("%s: closed with %q, want %q", c.message, reason, c.reason)
		}
	}
	busy, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
	idle, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
	busy.ask(t, `{"type":"greet","name":"kim"}`, `{"type":"greeted","hello":"kim"}`)
	s.drain(t, busy, idle)
}
