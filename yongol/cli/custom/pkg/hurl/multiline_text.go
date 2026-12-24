//ff:func feature=hurl type=parser control=sequence
//ff:what multilineText — 언어 이름, 선택적 ",", 속성, 공백, 줄바꿈 뒤 내용
package hurl

import (
	"slices"
)

// multilineText reads lang, an optional ",", attributes, spaces, a newline
// and the content of a json or xml multiline string.
func multilineText(r *reader, lang string) (Value, *parseError) {
	if err := tryLiteral(r, lang); err != nil {
		return Value{}, err
	}
	_ = tryLiteral(r, ",")
	attrs, err := multilineAttributes(r)
	if err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	if err := newline(r); err != nil {
		return Value{}, err
	}
	t, err := multilineContent(r, slices.Contains(attrs, "escape"))
	if err != nil {
		return Value{}, err
	}
	return Value{Kind: KindMultiline, Lang: lang, Attributes: attrs, Template: &t}, nil
}
