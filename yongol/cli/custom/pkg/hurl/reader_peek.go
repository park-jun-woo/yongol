//ff:func feature=hurl type=parser control=sequence
//ff:what reader.peek — 커서의 글자를 읽지 않고 본다(끝이면 false)
package hurl

// peek returns the rune at the cursor without advancing; ok is false at the
// end.
func (r *reader) peek() (rune, bool) {
	if r.isEOF() {
		return 0, false
	}
	return r.buf[r.idx], true
}
