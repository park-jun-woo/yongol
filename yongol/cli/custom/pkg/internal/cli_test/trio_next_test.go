//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what trioPeer.next — 다음 메시지나 닫기 프레임을 읽는다(조각은 잇고 ping에는 답한다). 10초 안에 없으면 실패
package cli_test

import "testing"

// next reads the next message or close frame: its opcode and payload.
// Fragments are joined and pings answered.
func (p *trioPeer) next(t *testing.T) (byte, []byte) {
	t.Helper()
	var opcode byte
	var message []byte
	for {
		head, payload := p.frame(t)
		switch op := head & 0x0f; op {
		case wsPing:
			p.send(t, wsPong, string(payload))
			continue
		case wsPong:
			continue
		case wsClose:
			return op, payload
		case wsText, wsBinary:
			opcode = op
		}
		message = append(message, payload...)
		if head&0x80 != 0 {
			return opcode, message
		}
	}
}
