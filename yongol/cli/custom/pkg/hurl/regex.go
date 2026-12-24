//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what regex — /패턴/ 을 읽는다(\/ 은 /). 닫히지 않거나 컴파일되지 않으면 회복 불가
package hurl

import (
	"strings"
)

// regex reads "/pattern/". "\/" stands for "/"; other escapes belong to the
// pattern. The pattern must compile (see checkRegex).
func regex(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "/"); err != nil {
		return Value{}, err
	}
	start := r.here()
	var b strings.Builder
	for {
		c, ok := r.read()
		if !ok {
			return Value{}, &parseError{pos: r.here(), kind: errRegexExpr, arg: "unexpected end of file"}
		}
		if c == '/' {
			break
		}
		if next, ok := r.peek(); c == '\\' && ok && next == '/' {
			c = '/'
			r.idx++
		}
		b.WriteRune(c)
	}
	if msg, basis := checkRegex(b.String()); msg != "" {
		return Value{}, &parseError{pos: start, kind: errRegexExpr, arg: msg, basis: basis}
	}
	return Value{Pos: pos, Kind: KindRegex, Text: b.String()}, nil
}
