//ff:func feature=hurl type=parser control=sequence
//ff:what reader.readFrom — start부터 커서까지의 글
package hurl

// readFrom returns the text from rune index start up to the cursor.
func (r *reader) readFrom(start int) string {
	return string(r.buf[start:r.idx])
}
