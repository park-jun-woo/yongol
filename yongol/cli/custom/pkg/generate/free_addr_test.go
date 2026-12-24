//ff:func feature=generate type=test-helper control=sequence
//ff:what freeAddr — 지금 비어 있는 127.0.0.1의 주소(호스트:포트)
package generate

import (
	"net"
	"testing"
)

// freeAddr returns an address of this machine nothing listens on.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}
