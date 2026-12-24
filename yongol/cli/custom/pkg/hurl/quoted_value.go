//ff:func feature=hurl type=parser control=sequence
//ff:what quotedValue — "..." 템플릿을 문자열 Value로
package hurl

// quotedValue reads a quoted template as a string Value.
func quotedValue(r *reader) (Value, *parseError) {
	t, err := quotedTemplate(r)
	if err != nil {
		return Value{}, err
	}
	return stringValue(t), nil
}
