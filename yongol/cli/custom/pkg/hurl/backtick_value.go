//ff:func feature=hurl type=parser control=sequence
//ff:what backtickValue — `...` 템플릿을 문자열 Value로
package hurl

// backtickValue reads a backtick template as a string Value.
func backtickValue(r *reader) (Value, *parseError) {
	t, err := backtickTemplate(r)
	if err != nil {
		return Value{}, err
	}
	return stringValue(t), nil
}
