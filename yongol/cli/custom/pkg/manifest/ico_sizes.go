//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what icoSizes — ICO 파일 머리(예약 0, 형식 1, 항목 수)와 항목 표에서 크기들을 읽는다(0은 256). 항목 자료가 파일 밖이면 오류
package manifest

import (
	"encoding/binary"
	"errors"
	"image"
)

// icoSizes reads the entry sizes of an ICO file: the 6-byte header
// (reserved 0, type 1, entry count) and a 16-byte directory entry per
// image, whose width and height bytes mean 256 when 0. Every entry's data
// must lie inside the file. The image data itself is not decoded.
func icoSizes(data []byte) ([]image.Point, error) {
	if len(data) < 6 || binary.LittleEndian.Uint16(data) != 0 || binary.LittleEndian.Uint16(data[2:]) != 1 {
		return nil, errors.New("no ICO header")
	}
	n := int(binary.LittleEndian.Uint16(data[4:]))
	if n == 0 || len(data) < 6+16*n {
		return nil, errors.New("no image entries")
	}
	var out []image.Point
	for i := range n {
		e := data[6+16*i:]
		size, off := uint64(binary.LittleEndian.Uint32(e[8:])), uint64(binary.LittleEndian.Uint32(e[12:]))
		if size == 0 || off+size > uint64(len(data)) {
			return nil, errors.New("an image entry lies outside the file")
		}
		out = append(out, image.Point{icoSide(e[0]), icoSide(e[1])})
	}
	return out, nil
}
