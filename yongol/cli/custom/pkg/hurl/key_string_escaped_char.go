//ff:func feature=hurl type=parser control=selection
//ff:what keyStringEscapedChar — 키 이스케이프(\# \: \\ \/ \b \f \n \r \t \u{..})
package hurl

// keyStringEscapedChar reads a backslash escape of a key string.
func keyStringEscapedChar(r *reader) (rune, *parseError) {
	if err := tryLiteral(r, "\\"); err != nil {
		return 0, err
	}
	pos := r.here()
	c, _ := r.read()
	switch c {
	case '#', ':', '\\', '/':
		return c, nil
	case 'b':
		return '\b', nil
	case 'f':
		return '\f', nil
	case 'n':
		return '\n', nil
	case 'r':
		return '\r', nil
	case 't':
		return '\t', nil
	case 'u':
		return unicodeEscape(r)
	}
	return 0, &parseError{pos: pos, kind: errEscapeChar}
}
