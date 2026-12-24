//ff:func feature=hurl type=parser control=sequence
//ff:what lineTerminator — 공백, 선택적 주석, 줄바꿈(또는 글 끝). 줄바꿈이 없으면 회복 불가
package hurl

// lineTerminator reads trailing spaces, an optional comment and a newline;
// the end of the text also ends a line. Anything else fails
// non-recoverably with "expecting 'line_terminator'". (hurl_core reads the
// comment with optional(); a comment only fails when there is no "#", so
// checking for "#" first is the same.)
func lineTerminator(r *reader) *parseError {
	zeroOrMoreSpaces(r)
	if c, ok := r.peek(); ok && c == '#' {
		comment(r)
	}
	if r.isEOF() {
		return nil
	}
	if err := newline(r); err != nil {
		return &parseError{pos: err.pos, kind: errExpecting, arg: "line_terminator"}
	}
	return nil
}
