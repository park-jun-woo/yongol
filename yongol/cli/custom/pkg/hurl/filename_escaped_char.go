//ff:func feature=hurl type=parser control=selection
//ff:what filenameEscapedChar — 파일 이름 이스케이프(\\ \b \f \n \r \t \# \; \공백 \{ \} \u{..}, 암호 꼴은 \:도)
package hurl

// filenameEscapedChar reads a backslash escape of a file name. With
// password set (a "cert" option: file:password) "\:" is allowed too and is
// kept as "\:" so the ':' is not read as the password separator.
func filenameEscapedChar(r *reader, password bool) (string, *parseError) {
	if err := tryLiteral(r, "\\"); err != nil {
		return "", err
	}
	pos := r.here()
	c, _ := r.read()
	switch {
	case c == '\\' || c == '#' || c == ';' || c == ' ' || c == '{' || c == '}':
		return string(c), nil
	case c == ':' && password:
		return "\\:", nil
	case c == 'u':
		u, err := unicodeEscape(r)
		return string(u), err
	}
	if v, ok := controlEscapes[c]; ok {
		return string(v), nil
	}
	return "", &parseError{pos: pos, kind: errEscapeChar}
}
