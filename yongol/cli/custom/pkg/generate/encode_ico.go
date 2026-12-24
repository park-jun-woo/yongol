//ff:func feature=generate type=util control=iteration dimension=1
//ff:what encodeICO — PNG 항목들을 ICO 파일 하나로 묶는다(머리, 항목 표, PNG 자료 순. 256 이상 변은 0)
package generate

import (
	"bytes"
	"encoding/binary"
	"image"
)

// encodeICO packs PNG images into an ICO file: the 6-byte header
// (reserved 0, type 1, count), one 16-byte directory entry per image
// (width and height, 0 for 256 or more; no palette; 1 plane; 32 bits;
// data size and offset) and the PNG data in the same order. sizes[i] is
// the size of pngs[i].
func encodeICO(sizes []image.Point, pngs [][]byte) []byte {
	var head, body bytes.Buffer
	le := binary.LittleEndian
	head.Write(le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), 1), uint16(len(pngs))))
	off := 6 + 16*len(pngs)
	for i, p := range pngs {
		e := []byte{icoByte(sizes[i].X), icoByte(sizes[i].Y), 0, 0}
		e = le.AppendUint16(le.AppendUint16(e, 1), 32)
		e = le.AppendUint32(le.AppendUint32(e, uint32(len(p))), uint32(off+body.Len()))
		head.Write(e)
		body.Write(p)
	}
	return append(head.Bytes(), body.Bytes()...)
}
