//ff:func feature=hurl type=parser control=sequence
//ff:what filenameOption — 파일 이름 옵션 값(cacert, key, output)을 문자열 Value로
package hurl

// filenameOption reads a file name option value as a string Value.
func filenameOption(r *reader) (Value, *parseError) {
	t, err := filename(r, false)
	if err != nil {
		return Value{}, err
	}
	return stringValue(t), nil
}
