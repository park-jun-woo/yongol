//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioMessages — asyncapi 하나뿐인 프로젝트는 cmd/main.go가 ws만 띄운다: 인증 없이 접속하고, 거절 메시지가 없으니 거절은 연결을 닫는다(4xx 1008, 5xx 1011, 메시지가 아닌 프레임 1003·1007)
package cli_test

import "testing"

func TestTrioMessages(t *testing.T) {
	s := startTrio(t, "messages only", "./cmd", nil, nil)
	for _, c := range []struct {
		opcode  byte
		message string
		code    int
		reason  string // "" is not compared
	}{
		{wsText, `{"type":"join","id":"j-1","room_name":"closed"}`, 1008, "Room is closed"},
		{wsText, `{"type":"join","id":"j-1","room_name":"broken"}`, 1011, "Room is broken"},
		{wsText, `{"type":"join","id":"j-1"}`, 1008, ""},
		{wsText, `{"type":"nothing"}`, 1008, ""},
		{wsBinary, `{"type":"greet","name":"kim"}`, 1003, "Not a text frame"},
		{wsText, `[1]`, 1007, "Not a JSON object"},
		{wsText, `{"type":"greet","type":"greet","name":"kim"}`, 1007, "Duplicate key"},
	} {
		p, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
		p.send(t, c.opcode, c.message)
		if reason := p.closed(t, c.code); c.reason != "" && reason != c.reason {
			t.Errorf("%s: closed with %q, want %q", c.message, reason, c.reason)
		}
	}
	busy, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
	idle, _ := trioJoin(t, s.ws, nil, "", "127.0.0.1")
	busy.ask(t, `{"type":"greet","name":"kim"}`, `{"type":"greeted","hello":"kim"}`)
	s.drain(t, busy, idle)
}
