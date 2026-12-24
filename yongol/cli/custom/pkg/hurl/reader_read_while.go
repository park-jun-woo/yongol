//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what reader.readWhile — 조건에 맞는 동안 읽어 그 글을 돌려준다
package hurl

// readWhile reads runes while pred holds and returns them.
func (r *reader) readWhile(pred func(rune) bool) string {
	start := r.idx
	for r.idx < len(r.buf) && pred(r.buf[r.idx]) {
		r.idx++
	}
	return string(r.buf[start:r.idx])
}
