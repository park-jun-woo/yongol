//ff:func feature=cli type=test-helper control=sequence
//ff:what trioDial — /ws에 WebSocket을 연다(TLS 설정과 토큰은 있을 때만). 101이 아니면 상태 코드, 연결이나 TLS 단계의 실패는 오류
package cli_test

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

// trioDial opens /ws at addr, over TLS when conf is not nil and with a
// bearer token when token is not empty. The peer is nil unless the status
// is 101.
func trioDial(t *testing.T, addr string, conf *tls.Config, token string) (*trioPeer, int, error) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, 0, err
	}
	t.Cleanup(func() { conn.Close() })
	if conf != nil {
		conn = tls.Client(conn, conf)
	}
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return nil, 0, err
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	key := base64.StdEncoding.EncodeToString(nonce)
	head := "GET /ws HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + key + "\r\n"
	if token != "" {
		head += "Authorization: Bearer " + token + "\r\n"
	}
	if _, err := conn.Write([]byte(head + "\r\n")); err != nil {
		return nil, 0, err
	}
	r := bufio.NewReader(conn)
	resp, err := http.ReadResponse(r, nil)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		resp.Body.Close()
		return nil, resp.StatusCode, nil
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if got := resp.Header.Get("Sec-WebSocket-Accept"); got != base64.StdEncoding.EncodeToString(sum[:]) {
		return nil, 0, fmt.Errorf("Sec-WebSocket-Accept is %q", got)
	}
	return &trioPeer{conn, r}, resp.StatusCode, nil
}
