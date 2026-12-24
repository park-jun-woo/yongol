//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what version — "HTTP" 또는 HTTP/1.0 /1.1 /2 /3 /*. "HTTP"가 없으면 회복 가능, 틀린 버전은 회복 불가
package hurl

// httpVersions are the suffixes allowed after "HTTP/".
var httpVersions = []string{"/1.0", "/1.1", "/2", "/3", "/*"}

// version reads the HTTP version of a response line.
func version(r *reader) (string, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "HTTP"); err != nil {
		return "", err
	}
	if c, ok := r.peek(); ok && isSpace(c) {
		return "HTTP", nil
	}
	for _, v := range httpVersions {
		if c, _ := r.peek(); c == '/' && tryLiteral(r, v) == nil {
			return "HTTP" + v, nil
		}
	}
	return "", &parseError{pos: pos, kind: errVersion}
}
