//ff:func feature=cli type=test-helper control=sequence
//ff:what trioServer.push — HTTP 요청이 연결 id로 소식을 보낸다: 그 연결만 받고 sent true, 없는 연결과 닫힌 연결은 sent false
package cli_test

import (
	"crypto/tls"
	"testing"
	"time"
)

// push sends news over HTTP to the connection id of to; other must not see
// it. It closes to at the end.
func (s *trioServer) push(t *testing.T, conf *tls.Config, to, other *trioPeer, id string) {
	t.Helper()
	s.request(t, conf, s.member, "POST /push", `{"to":"`+id+`","body":"hi"}`, `200 {"sent":true}`)
	to.ask(t, "", `{"type":"news","body":"hi"}`)
	other.ask(t, `{"type":"greet","name":"kim"}`, `{"type":"greeted","hello":"kim"}`)
	s.request(t, conf, s.member, "POST /push", `{"to":"nobody","body":"hi"}`, `200 {"sent":false}`)
	to.send(t, wsClose, "\x03\xe8") // 1000
	to.closed(t, 1000)
	time.Sleep(200 * time.Millisecond) // the server forgets the connection after its answer
	s.request(t, conf, s.member, "POST /push", `{"to":"`+id+`","body":"hi"}`, `200 {"sent":false}`)
}
