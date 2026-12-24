//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what base64Text — base64 글(공백·탭·줄바꿈 허용)을 "=" 채움 뒤나 다른 글자 앞까지 읽는다
package hurl

// base64Text reads base64 characters, spaces, tabs and newlines; it stops
// after padding "=" or before any other character, as hurl_core's base64
// parser does.
func base64Text(r *reader) {
	for !r.isEOF() {
		if r.readWhile(func(c rune) bool { return c == '=' }) != "" {
			return
		}
		c, _ := r.peek()
		if !isBase64Char(c) && c != ' ' && c != '\n' && c != '\t' {
			return
		}
		r.idx++
	}
}
