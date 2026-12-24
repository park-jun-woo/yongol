//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what jsonArray — JSON 배열(빈 배열 허용, 끝 쉼표는 회복 불가)
package hurl

// jsonArray reads "[" elements "]".
func jsonArray(r *reader) (JSONValue, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "["); err != nil {
		return JSONValue{}, err
	}
	jsonWhitespace(r)
	v := JSONValue{Pos: pos, Kind: JSONArray}
	for c, ok := r.peek(); !ok || c != ']'; c, ok = r.peek() {
		if len(v.Elements) > 0 && (!ok || c != ',') {
			break
		}
		if err := jsonTrailingComma(r, ']', len(v.Elements)); err != nil {
			return JSONValue{}, err
		}
		el, err := jsonElement(r)
		if err != nil {
			return JSONValue{}, err
		}
		v.Elements = append(v.Elements, el)
	}
	if err := literal(r, "]"); err != nil {
		return JSONValue{}, err
	}
	return v, nil
}
