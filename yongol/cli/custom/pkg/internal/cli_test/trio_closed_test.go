//ff:func feature=cli type=test-helper control=sequence
//ff:what trioPeer.closed — 다음 프레임이 그 코드의 닫기 프레임이어야 한다. 닫기에 답하고 이유를 돌려준다
package cli_test

import (
	"encoding/binary"
	"testing"
)

// closed reads the next frame, which must be a close frame with code,
// answers it and returns its reason.
func (p *trioPeer) closed(t *testing.T, code int) string {
	t.Helper()
	op, payload := p.next(t)
	if op != wsClose || len(payload) < 2 || int(binary.BigEndian.Uint16(payload)) != code {
		t.Fatalf("ws opcode %d with %q, want a close frame with %d", op, payload, code)
	}
	p.conn.Write([]byte{0x80 | wsClose, 0x80 | 2, 0, 0, 0, 0, payload[0], payload[1]}) // a zero mask; the server may be gone
	p.conn.Close()
	return string(payload[2:])
}
