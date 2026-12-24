//ff:func feature=hurl type=parser control=sequence
//ff:what variableValue — variable 옵션의 값(null, bool, 수, "글", 줄 끝까지 글). 실패는 회복 불가
package hurl

// variableValue reads the value of a variable option.
func variableValue(r *reader) (Value, *parseError) {
	v, err := choice(r, []parseFn[Value]{nullValue, boolValue, number, quotedValue, unquotedValue})
	if err != nil {
		return Value{}, &parseError{pos: err.pos, kind: errExpecting, arg: "variable value"}
	}
	return v, nil
}
