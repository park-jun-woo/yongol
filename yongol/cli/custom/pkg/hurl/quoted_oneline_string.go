//ff:func feature=hurl type=parser control=sequence
//ff:what quotedOnelineString — 이스케이프 없는 "..." 한 줄 글(쿠키 경로용)
package hurl

// quotedOnelineString reads '"', everything up to the next '"' or newline
// (no escapes), and '"'.
func quotedOnelineString(r *reader) (string, *parseError) {
	if err := literal(r, "\""); err != nil {
		return "", err
	}
	s := r.readWhile(func(c rune) bool { return c != '"' && c != '\n' })
	if err := literal(r, "\""); err != nil {
		return "", err
	}
	return s, nil
}
