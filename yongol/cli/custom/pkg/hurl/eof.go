//ff:func feature=hurl type=parser control=sequence
//ff:what eof — 글 끝이어야 한다. 아니면 회복 불가 "expecting 'eof'"
package hurl

// eof requires the end of the text.
func eof(r *reader) *parseError {
	if r.isEOF() {
		return nil
	}
	return &parseError{pos: r.here(), kind: errExpecting, arg: "eof"}
}
