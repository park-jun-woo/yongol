//ff:func feature=hurl type=parser control=sequence
//ff:what jsonMember — 객체 멤버 하나("키": 값). ":" 뒤에 값이 없으면 회복 불가 "empty element"
package hurl

// parseJsonMember reads one object member and the whitespace around it.
func parseJsonMember(r *reader) (JSONMember, *parseError) {
	jsonWhitespace(r)
	key, err := nonRecoverable(r, jsonStringTemplate)
	if err != nil {
		return JSONMember{}, err
	}
	jsonWhitespace(r)
	if err := literal(r, ":"); err != nil {
		return JSONMember{}, err
	}
	colon := r.here()
	jsonWhitespace(r)
	if c, ok := r.peek(); !ok || c == '}' {
		return JSONMember{}, &parseError{pos: colon, kind: errJSONEmptyElement}
	}
	v, err := jsonValueInside(r)
	if err != nil {
		return JSONMember{}, err
	}
	jsonWhitespace(r)
	return JSONMember{Pos: key.Pos, Key: key, Value: v}, nil
}
