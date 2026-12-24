//ff:func feature=hurl type=parser control=sequence
//ff:what cookiePath — cookie 쿼리의 "이름[속성]"을 이름 Value와 선택적 속성 Value로. 버려지는 뒷글은 진단
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// cookiePath reads the quoted cookie path of a cookie query: a cookie name
// (a template up to "[") and an optional "[attribute]". The quoted text has
// no escapes. Hurl 6.0.0 ignores text after the name template ("#..." or
// words after a tab) and after the attribute; that text is reported.
func cookiePath(r *reader) ([]Value, *parseError) {
	quote := r.here()
	s, err := quotedOnelineString(r)
	if err != nil {
		return nil, err
	}
	at := diagnostic.Pos{File: quote.File, Line: quote.Line, Col: quote.Col + 1}
	sub := newReader(s, at, r.ignored)
	nameText := sub.readWhile(func(c rune) bool { return c != '[' })
	nameReader := newReader(nameText, at, r.ignored)
	name, err := unquotedTemplate(nameReader)
	if err != nil {
		return nil, err
	}
	ignoreRest(nameReader, "after the cookie name")
	out := []Value{stringValue(name)}
	attr, ok, err := optional(sub, cookieAttribute)
	if err != nil {
		return nil, err
	}
	if ok {
		out = append(out, attr)
	}
	ignoreRest(sub, "after the cookie path")
	return out, nil
}
