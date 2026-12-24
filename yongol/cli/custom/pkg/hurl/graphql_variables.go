//ff:func feature=hurl type=parser control=sequence
//ff:what graphQLVariables — "variables" 공백 JSON객체 공백·줄바꿈. 객체가 아니면 회복 불가
package hurl

// graphQLVariables reads "variables", spaces, a JSON object and the
// whitespace after it. A non-object fails non-recoverably.
func graphQLVariables(r *reader) (JSONValue, *parseError) {
	if err := tryLiteral(r, "variables"); err != nil {
		return JSONValue{}, err
	}
	zeroOrMoreSpaces(r)
	pos := r.here()
	v, err := jsonObject(r)
	if err != nil {
		return JSONValue{}, &parseError{pos: pos, kind: errGraphQLVariables}
	}
	jsonWhitespace(r)
	return v, nil
}
