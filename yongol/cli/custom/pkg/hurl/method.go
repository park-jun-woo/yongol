//ff:func feature=hurl type=parser control=sequence
//ff:what method — 대문자 ASCII 메서드 이름. 글 끝이면 회복 가능, 그 밖의 잘못은 회복 불가
package hurl

import "strings"

// method reads the request method: ASCII letters, all upper case. At the
// end of the text it fails recoverably (no more entries).
func method(r *reader) (string, *parseError) {
	pos := r.here()
	if r.isEOF() {
		return "", &parseError{pos: pos, recoverable: true, kind: errMethod, arg: "<EOF>"}
	}
	name := r.readWhile(func(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') })
	if name == "" || strings.ToUpper(name) != name {
		return "", &parseError{pos: pos, kind: errMethod, arg: name}
	}
	return name, nil
}
