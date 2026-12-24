//ff:func feature=hurl type=parser control=sequence
//ff:what jsonValueInside — 배열·객체 안의 JSON 값(빈 원소·값 없음은 회복 불가)
package hurl

// jsonValueInside reads a JSON value inside an array or object, where a
// failure is always a syntax error: "," at the cursor is an empty element,
// and a value that matches nothing is "expecting a boolean, number,
// string, array, object or null".
func jsonValueInside(r *reader) (JSONValue, *parseError) {
	if c, ok := r.peek(); ok && c == ',' {
		return JSONValue{}, &parseError{pos: r.here(), kind: errJSONEmptyElement}
	}
	v, err := parseJsonValue(r)
	if err != nil && err.recoverable {
		return v, &parseError{pos: err.pos, kind: errJSONExpectingElement}
	}
	if err != nil {
		return v, withRecoverable(err, false)
	}
	return v, nil
}
