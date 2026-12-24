//ff:func feature=hurl type=parser control=sequence
//ff:what jsonElement — 배열 원소 하나(앞뒤 공백 포함)
package hurl

// jsonElement reads one array element and the whitespace around it.
func jsonElement(r *reader) (JSONValue, *parseError) {
	jsonWhitespace(r)
	v, err := jsonValueInside(r)
	if err != nil {
		return v, err
	}
	jsonWhitespace(r)
	return v, nil
}
