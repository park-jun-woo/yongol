//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what jsonObject — JSON 객체(빈 객체 허용, 끝 쉼표는 회복 불가)
package hurl

// jsonObject reads "{" members "}".
func jsonObject(r *reader) (JSONValue, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "{"); err != nil {
		return JSONValue{}, err
	}
	jsonWhitespace(r)
	v := JSONValue{Pos: pos, Kind: JSONObject}
	for c, ok := r.peek(); !ok || c != '}'; c, ok = r.peek() {
		if len(v.Members) > 0 && (!ok || c != ',') {
			break
		}
		if err := jsonTrailingComma(r, '}', len(v.Members)); err != nil {
			return JSONValue{}, err
		}
		m, err := parseJsonMember(r)
		if err != nil {
			return JSONValue{}, err
		}
		v.Members = append(v.Members, m)
	}
	if err := literal(r, "}"); err != nil {
		return JSONValue{}, err
	}
	return v, nil
}
