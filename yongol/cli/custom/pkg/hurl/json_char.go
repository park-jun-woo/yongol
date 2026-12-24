//ff:func feature=hurl type=parser control=sequence
//ff:what jsonChar — JSON 문자열 글자 하나(이스케이프 또는 보통 글자). 제어 글자는 회복 가능한 실패
package hurl

import "strings"

// jsonChar reads one character of a JSON string: a JSON escape or a plain
// rune. The end of the text, a backslash that is not an escape, \b, \n,
// \f, \r or \t fails recoverably.
func jsonChar(r *reader) (encChar, *parseError) {
	start := r.idx
	pos := r.here()
	c, err := jsonEscapeChar(r)
	if err == nil {
		return encChar{c: c, s: r.readFrom(start), pos: pos}, nil
	}
	if !err.recoverable {
		return encChar{}, err
	}
	r.idx = start
	c, ok := r.read()
	if !ok || strings.ContainsRune("\\\b\n\f\r\t", c) {
		return encChar{}, &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "char"}
	}
	return encChar{c: c, s: string(c), pos: pos}, nil
}
