//ff:func feature=cli type=test control=sequence
//ff:what TestTrioCommit — 트랜잭션 안에서 보낸 ws 메시지는 커밋한 뒤에만 나간다: HTTP op와 ws op의 성공, 보낸 뒤의 거절, 커밋의 실패(진짜 PostgreSQL)
package cli_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestTrioCommit(t *testing.T) {
	if _, err := exec.LookPath("sqlc"); err != nil {
		t.Skip("sqlc")
	}
	// A deferred constraint is looked at when the transaction commits.
	url := trioPostgres(t, strings.Replace(trioNotes[2], "UNIQUE", "UNIQUE DEFERRABLE INITIALLY DEFERRED", 1))
	s := startTrio(t, "notes", "./cmd/hub", []string{"serve"}, []string{"DATABASE_URL=" + url})
	p, id := trioJoin(t, s.ws, nil, s.member, float64(7))
	push := func(body, want string) {
		t.Helper()
		s.request(t, nil, s.member, "POST /push", `{"to":"`+id+`","body":"`+body+`"}`, want)
	}
	push("one", `200 {"sent":true}`)
	p.ask(t, "", `{"type":"news","body":"one"}`)
	push("fail", "409") // refused after the message was sent
	push("one", "500")  // the commit fails
	push("two", `200 {"sent":true}`)
	p.ask(t, "", `{"type":"news","body":"two"}`) // the very next frame

	p.ask(t, `{"type":"work"}`, `{"type":"news","body":"started"}`)
	p.ask(t, "", `{"type":"worked","done":true}`)
	p.ask(t, `{"type":"work"}`, `{"type":"rejected","status":500,"code":"","message":"Internal error"}`)
	p.ask(t, `{"type":"greet","name":"kim"}`, `{"type":"greeted","hello":"kim"}`)

	psql := exec.Command("psql", url, "-XAtc", "SELECT string_agg(body, ',' ORDER BY id) FROM notes")
	if out, err := psql.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "one,two,work" {
		t.Errorf("notes: %s %v", out, err)
	}
}
