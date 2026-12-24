//ff:func feature=cli type=test-helper control=sequence
//ff:what freeAddress — 지금 비어 있는 127.0.0.1의 주소
package cli_test

import (
	"net"
	"testing"
)

func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}
