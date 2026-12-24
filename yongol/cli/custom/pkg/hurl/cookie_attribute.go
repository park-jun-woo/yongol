//ff:func feature=hurl type=parser control=sequence
//ff:what cookieAttribute — 쿠키 경로의 "[속성]"(대소문자 무시, 정규 철자로). 모르는 속성은 회복 불가
package hurl

import (
	"strings"
	"unicode"
)

// cookieAttribute reads "[ attribute ]" of a cookie path and returns the
// attribute in its canonical spelling (Max-Age, HttpOnly, ...).
func cookieAttribute(r *reader) (Value, *parseError) {
	if err := tryLiteral(r, "["); err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	pos := r.here()
	name := r.readWhile(func(c rune) bool { return unicode.IsLetter(c) || c == '-' })
	canonical, ok := cookieAttributes[strings.ToLower(name)]
	if !ok {
		return Value{}, &parseError{pos: pos, kind: errInvalidCookieAttribute}
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, "]"); err != nil {
		return Value{}, err
	}
	return literalValue(pos, canonical), nil
}
