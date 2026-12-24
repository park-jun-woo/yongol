//ff:func feature=hurl type=parser control=sequence
//ff:what jsonString — JSON 문자열 값(자리표시자 허용)
package hurl

// jsonString reads a JSON string value.
func jsonString(r *reader) (JSONValue, *parseError) {
	t, err := jsonStringTemplate(r)
	if err != nil {
		return JSONValue{}, err
	}
	return JSONValue{Pos: t.Pos, Kind: JSONString, String: &t}, nil
}
