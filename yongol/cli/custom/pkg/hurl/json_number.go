//ff:func feature=hurl type=parser control=sequence
//ff:what jsonNumber — JSON 수(부호, 정수부, 소수부, 지수부). 정수부가 없으면 회복 가능
package hurl

// jsonNumber reads a JSON number. No integer digit fails recoverably; "."
// without digits fails non-recoverably. As in hurl_core the exponent digits
// may be empty. Text keeps the source spelling.
func jsonNumber(r *reader) (JSONValue, *parseError) {
	start := r.idx
	pos := r.here()
	_ = tryLiteral(r, "-")
	if tryLiteral(r, "0") != nil && r.readWhile(isDigit) == "" {
		return JSONValue{}, &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "number"}
	}
	if tryLiteral(r, ".") == nil && r.readWhile(isDigit) == "" {
		return JSONValue{}, &parseError{pos: r.here(), kind: errExpecting, arg: "digits"}
	}
	if c, ok := r.peek(); ok && (c == 'e' || c == 'E') {
		r.idx++
		_, _ = tryLiterals(r, "-", "+")
		r.readWhile(isDigit)
	}
	return JSONValue{Pos: pos, Kind: JSONNumber, Text: r.readFrom(start)}, nil
}
