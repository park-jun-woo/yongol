//ff:type feature=cli type=test-helper
//ff:what trioPeer — 시험용 최소 WebSocket 클라이언트 연결(RFC 6455). 엔진 모듈에 클라이언트 의존성을 더하지 않으려고 직접 쓴다
package cli_test

import (
	"bufio"
	"net"
)

// The opcodes of RFC 6455 that the tests send or read.
const (
	wsText   = 1
	wsBinary = 2
	wsClose  = 8
	wsPing   = 9
	wsPong   = 10
)

// trioPeer is one opened WebSocket connection, seen from the client.
type trioPeer struct {
	conn net.Conn
	r    *bufio.Reader
}
