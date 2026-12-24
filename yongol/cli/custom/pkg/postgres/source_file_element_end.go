//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.elementEnd — offset에서 시작하는 목록 요소(열·제약)의 끝 바이트 오프셋
package postgres

import "math"

// elementEnd returns the end offset of the list element (column
// definition, table constraint) that starts at offset: the end of its last
// non-comment token before the next "," / ")" / ";" at depth 0.
func (f *sourceFile) elementEnd(offset int) int {
	from := f.tokenAt(offset)
	last, _ := f.scanSpan(from, math.MaxInt)
	if last < 0 {
		return offset
	}
	return int(f.tokens[last].End)
}
