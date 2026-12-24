//ff:func feature=hurl type=parser control=sequence
//ff:what reader.isEOF — 커서가 글 끝인지
package hurl

// isEOF reports whether the cursor is at the end of the text.
func (r *reader) isEOF() bool {
	return r.idx == len(r.buf)
}
