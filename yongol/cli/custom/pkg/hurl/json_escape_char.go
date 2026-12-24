//ff:func feature=hurl type=parser control=selection
//ff:what jsonEscapeChar — JSON 이스케이프(\" \\ \/ \b \n \f \r \t \uXXXX)
package hurl

// jsonEscapeChar reads a JSON backslash escape.
func jsonEscapeChar(r *reader) (rune, *parseError) {
	if err := tryLiteral(r, "\\"); err != nil {
		return 0, err
	}
	pos := r.here()
	c, _ := r.read()
	switch c {
	case '"', '\\', '/':
		return c, nil
	case 'u':
		return jsonUnicode(r)
	}
	if v, ok := controlEscapes[c]; ok {
		return v, nil
	}
	return 0, &parseError{pos: pos, kind: errEscapeChar}
}
