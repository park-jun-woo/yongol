//ff:func feature=hurl type=parser control=sequence
//ff:what anyChar — 이스케이프 또는 보통 글자 하나. except·제어 글자·끝이면 회복 가능한 실패
package hurl

import "strings"

// anyChar reads one template character: an escape sequence or a plain
// rune. A rune in except, a backslash, \b, \n, \f, \r, \t or the end of the
// text fails recoverably. It returns the decoded rune and its source text.
func anyChar(r *reader, except string) (rune, string, *parseError) {
	start := r.idx
	pos := r.here()
	c, err := escapeChar(r)
	if err == nil {
		return c, r.readFrom(start), nil
	}
	if !err.recoverable {
		return 0, "", err
	}
	r.idx = start
	c, ok := r.read()
	if !ok || strings.ContainsRune(except, c) || strings.ContainsRune("\\\b\n\f\r\t", c) {
		return 0, "", &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "char"}
	}
	return c, string(c), nil
}
