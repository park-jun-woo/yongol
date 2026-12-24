//ff:func feature=hurl type=parser control=sequence
//ff:what body — 요청·응답 본문(여러 줄 글, `글`, JSON, XML, base64, hex, file)과 줄 끝
package hurl

// body reads a body after optional blank lines, then its line terminator.
// A text that starts no body kind fails recoverably (no body).
func body(r *reader) (Value, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	v, err := choice(r, []parseFn[Value]{multilineValue, backtickValue, jsonBodyValue, xmlValue, base64Value, hexBytesValue, fileValue})
	if err != nil {
		return Value{}, err
	}
	if err := lineTerminator(r); err != nil {
		return Value{}, err
	}
	return v, nil
}
