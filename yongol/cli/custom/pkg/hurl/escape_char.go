//ff:func feature=hurl type=parser control=selection
//ff:what escapeChar — 문자열 이스케이프(\# \" \` \\ \/ \b \n \f \r \t \u{..}). "\"가 없으면 회복 가능, 모르는 글자면 회복 불가
package hurl

// escapeChar reads a backslash escape of a quoted, backtick or unquoted
// string and returns the rune it stands for.
func escapeChar(r *reader) (rune, *parseError) {
	if err := tryLiteral(r, "\\"); err != nil {
		return 0, err
	}
	pos := r.here()
	c, _ := r.read()
	switch c {
	case '#', '"', '`', '\\', '/':
		return c, nil
	case 'b':
		return '\b', nil
	case 'n':
		return '\n', nil
	case 'f':
		return '\f', nil
	case 'r':
		return '\r', nil
	case 't':
		return '\t', nil
	case 'u':
		return unicodeEscape(r)
	}
	return 0, &parseError{pos: pos, kind: errEscapeChar}
}
