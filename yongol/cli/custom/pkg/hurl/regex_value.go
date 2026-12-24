//ff:func feature=hurl type=parser control=sequence
//ff:what regexValue — "문자열" 또는 /정규식/ 인자. 둘 다 아니면 회복 불가 "expecting '\" or /'"
package hurl

// regexValue reads a quoted template or a /regex/; any failure is
// non-recoverable.
func regexValue(r *reader) (Value, *parseError) {
	v, err := choice(r, []parseFn[Value]{quotedValue, regex})
	if err != nil {
		return v, &parseError{pos: err.pos, kind: errExpecting, arg: "\" or /"}
	}
	return v, nil
}
