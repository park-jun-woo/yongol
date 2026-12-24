//ff:func feature=cli type=test-helper control=sequence
//ff:what trioPeer.frame — 프레임 하나를 읽어 첫 바이트(FIN과 opcode)와 내용을 돌려준다. 서버의 프레임은 마스크하지 않는다
package cli_test

import (
	"encoding/binary"
	"io"
	"testing"
	"time"
)

// frame reads one frame: its first byte (FIN and the opcode) and payload.
func (p *trioPeer) frame(t *testing.T) (byte, []byte) {
	t.Helper()
	p.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	read := func(n uint64) []byte {
		b := make([]byte, n)
		if _, err := io.ReadFull(p.r, b); err != nil {
			t.Fatalf("ws read: %v", err)
		}
		return b
	}
	head := read(2)
	size := uint64(head[1])
	switch size {
	case 126:
		size = uint64(binary.BigEndian.Uint16(read(2)))
	case 127:
		size = binary.BigEndian.Uint64(read(8))
	}
	if head[0]&0x70 != 0 || head[1]&0x80 != 0 || size > 1<<20 {
		t.Fatalf("ws frame header %x with size %d: reserved bits, a mask or too long", head, size)
	}
	return head[0], read(size)
}
