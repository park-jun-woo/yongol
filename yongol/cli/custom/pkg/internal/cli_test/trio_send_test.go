//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what trioPeer.send — 프레임 하나를 마스크해 보낸다
package cli_test

import (
	"crypto/rand"
	"encoding/binary"
	"testing"
	"time"
)

// send writes one final, masked frame.
func (p *trioPeer) send(t *testing.T, opcode byte, payload string) {
	t.Helper()
	frame := []byte{0x80 | opcode}
	switch n := len(payload); {
	case n < 126:
		frame = append(frame, 0x80|byte(n))
	case n < 1<<16:
		frame = binary.BigEndian.AppendUint16(append(frame, 0x80|126), uint16(n))
	default:
		frame = binary.BigEndian.AppendUint64(append(frame, 0x80|127), uint64(n))
	}
	mask := make([]byte, 4)
	rand.Read(mask)
	frame = append(frame, mask...)
	for i := range len(payload) {
		frame = append(frame, payload[i]^mask[i%4])
	}
	p.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := p.conn.Write(frame); err != nil {
		t.Fatalf("ws write: %v", err)
	}
}
