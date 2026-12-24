//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what awaitListener — 주소가 접속을 받을 때까지 15초까지 기다린다
package cli_test

import (
	"net"
	"testing"
	"time"
)

func awaitListener(t *testing.T, addr string) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if conn, err := net.Dial("tcp", addr); err == nil {
			conn.Close()
			return
		}
	}
	t.Fatalf("no listener at %s", addr)
}
