//ff:func feature=cli type=test-helper control=sequence
//ff:what trioServer.drain — 일하는 연결과 쉬는 연결이 있을 때 SIGTERM: 쉬는 쪽은 바로 1001, 일하는 쪽은 답을 받은 뒤 1001, 프로세스는 종료 코드 0
package cli_test

import (
	"syscall"
	"testing"
	"time"
)

// drain stops the server with SIGTERM while busy runs Work (1.5 seconds;
// its first step tells busy that it has started) and idle does nothing.
func (s *trioServer) drain(t *testing.T, busy, idle *trioPeer) {
	t.Helper()
	busy.ask(t, `{"type":"work"}`, `{"type":"news","body":"started"}`)
	signaled := time.Now()
	if err := s.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	idle.closed(t, 1001)
	if waited := time.Since(signaled); waited > time.Second {
		t.Errorf("the idle connection was closed after %v, with the busy one", waited)
	}
	busy.ask(t, "", `{"type":"worked","done":true}`)
	busy.closed(t, 1001)
	if err := s.cmd.Wait(); err != nil {
		t.Errorf("after SIGTERM: %v", err)
	}
}
