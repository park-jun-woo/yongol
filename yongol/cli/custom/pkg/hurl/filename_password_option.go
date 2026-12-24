//ff:func feature=hurl type=parser control=sequence
//ff:what filenamePasswordOption — cert 옵션 값(파일:암호)을 문자열 Value로
package hurl

// filenamePasswordOption reads the cert option value (file[:password]) as a
// string Value.
func filenamePasswordOption(r *reader) (Value, *parseError) {
	t, err := filename(r, true)
	if err != nil {
		return Value{}, err
	}
	return stringValue(t), nil
}
