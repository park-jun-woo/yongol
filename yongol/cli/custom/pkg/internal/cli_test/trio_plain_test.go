//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioPlain — 세 계약의 서버를 명령이 띄운다(HTTP와 ws): 같은 업무의 세 입구, 토큰과 역할, 답과 correlation, 거절, 닫기 코드, 연결로 보내기, 큐, SIGTERM
package cli_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestTrioPlain(t *testing.T) {
	s := startTrio(t, "plain", "./cmd/hub", []string{"serve"}, nil)
	stranger := trioToken(strings.Repeat("x", 40), "member") // signed with another secret

	// One flow, three doors.
	out, err := exec.Command(s.binary, "hello", "kim").Output()
	if err != nil || strings.TrimSpace(string(out)) != `{"hello":"kim"}` {
		t.Errorf("command: %q, %v", out, err)
	}
	s.request(t, nil, s.member, "GET /hello/kim", "", `200 {"hello":"kim"}`)
	for _, c := range []struct {
		name, token string
		status      int
	}{
		{"no token", "", 401},
		{"not a token", "nonsense", 401},
		{"another secret", stranger, 401},
		{"another role", s.visitor, 403},
	} {
		s.request(t, nil, c.token, "GET /hello/kim", "", map[int]string{401: "401", 403: "403"}[c.status])
		if p, status, err := trioDial(t, s.ws, nil, c.token); p != nil || status != c.status {
			t.Errorf("ws with %s: status %d, %v, want %d", c.name, status, err, c.status)
		}
	}

	// Answers, refusals and the connection that outlives them.
	a, id := trioJoin(t, s.ws, nil, s.member, float64(7))
	b, _ := trioJoin(t, s.ws, nil, s.member, float64(7))
	long := strings.Repeat("k", 60_000) // under body_limit, over the 32 KiB default of the library
	a.ask(t, `{"type":"greet","name":"`+long+`"}`, `{"type":"greeted","hello":"`+long+`"}`)
	a.ask(t, `{"type":"join","id":"j-2","room_name":"closed"}`, `{"type":"rejected","status":409,"code":"","message":"Room is closed","re":"j-2"}`)
	a.ask(t, `{"type":"join","id":"j-3","room_name":"broken"}`, `{"type":"rejected","status":503,"code":"","message":"Room is broken","re":"j-3"}`)
	for _, message := range []string{`{"type":"join","id":"j-4"}`, `{"type":"greet","name":"kim","extra":1}`, `{"type":"nothing"}`, `{}`} {
		a.send(t, wsText, message)
		if got := a.hear(t); got["type"] != "rejected" || got["status"] != float64(400) {
			t.Errorf("%s: got %v, want a rejection with 400", message, got)
		}
	}

	// Frames that hold no message are refused too; one too big closes the
	// connection.
	for _, c := range []struct {
		opcode           byte
		payload, message string
	}{
		{wsBinary, `{"type":"greet","name":"kim"}`, "Not a text frame"},
		{wsText, `[1]`, "Not a JSON object"},
		{wsText, `{"type":`, "Not a JSON object"},
		{wsText, "{\"type\":\"greet\",\"name\":\"\xff\"}", "Not a JSON object"},
		{wsText, `{"type":"greet","name":"kim","name":"lee"}`, "Duplicate key"},
	} {
		a.send(t, c.opcode, c.payload)
		a.ask(t, "", `{"type":"rejected","status":400,"code":"","message":"`+c.message+`"}`)
	}
	huge, _ := trioJoin(t, s.ws, nil, s.member, float64(7))
	huge.send(t, wsText, `{"type":"greet","name":"`+strings.Repeat("k", 66_000)+`"}`)
	huge.closed(t, 1009)

	// The queue topic news is not the ws message news: the handler runs and
	// the next frame of a connection is the answer to its own question.
	s.request(t, nil, s.member, "POST /tell", `{"body":"psst"}`, `200 {"told":"psst"}`)
	s.request(t, nil, s.member, "GET /heard", "", `200 {"count":1}`)
	b.ask(t, `{"type":"greet","name":"lee"}`, `{"type":"greeted","hello":"lee"}`)

	s.push(t, nil, a, b, id)
	busy, _ := trioJoin(t, s.ws, nil, s.member, float64(7))
	s.drain(t, busy, b)
}
