//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what writeTestICO — 시험용으로 주어진 정사각 크기들의 PNG 항목을 담은 ICO를 path에 쓴다
package manifest

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"testing"
)

// writeTestICO writes at path an ICO holding one PNG entry per side.
func writeTestICO(t *testing.T, path string, sides ...int) {
	t.Helper()
	var head, body bytes.Buffer
	_ = binary.Write(&head, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sides))})
	off := 6 + 16*len(sides)
	for _, s := range sides {
		var p bytes.Buffer
		if err := png.Encode(&p, image.NewNRGBA(image.Rect(0, 0, s, s))); err != nil {
			t.Fatal(err)
		}
		_ = binary.Write(&head, binary.LittleEndian, struct {
			W, H, C, R   uint8
			Planes, Bits uint16
			Size, Offset uint32
		}{uint8(s % 256), uint8(s % 256), 0, 0, 1, 32, uint32(p.Len()), uint32(off + body.Len())})
		body.Write(p.Bytes())
	}
	writeTestFile(t, path, append(head.Bytes(), body.Bytes()...))
}
