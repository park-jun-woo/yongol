//ff:func feature=hurl type=parser control=sequence
//ff:what unicodeEscape — \u 뒤의 "{16진수}"를 글자로. 유효하지 않은 코드 포인트는 회복 불가
package hurl

import "unicode/utf8"

// unicodeEscape reads "{hex}" after "\u" and returns that code point.
func unicodeEscape(r *reader) (rune, *parseError) {
	if err := literal(r, "{"); err != nil {
		return 0, err
	}
	v, err := hexValue(r)
	if err != nil {
		return 0, err
	}
	if !utf8.ValidRune(rune(v)) {
		return 0, &parseError{pos: r.here(), kind: errUnicode}
	}
	if err := literal(r, "}"); err != nil {
		return 0, err
	}
	return rune(v), nil
}
