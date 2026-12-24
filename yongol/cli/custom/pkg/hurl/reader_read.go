//ff:func feature=hurl type=parser control=sequence
//ff:what reader.read — 글자 하나를 읽고 커서를 옮긴다(끝이면 false)
package hurl

// read returns the rune at the cursor and advances; ok is false at the end.
func (r *reader) read() (rune, bool) {
	if r.isEOF() {
		return 0, false
	}
	r.idx++
	return r.buf[r.idx-1], true
}
