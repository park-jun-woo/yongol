//ff:func feature=hurl type=parser control=sequence
//ff:what unquotedValue — 줄 끝까지의 템플릿을 문자열 Value로
package hurl

// unquotedValue reads an unquoted template as a string Value.
func unquotedValue(r *reader) (Value, *parseError) {
	t, err := unquotedTemplate(r)
	if err != nil {
		return Value{}, err
	}
	return stringValue(t), nil
}
