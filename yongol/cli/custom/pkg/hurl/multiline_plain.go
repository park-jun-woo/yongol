//ff:func feature=hurl type=parser control=sequence
//ff:what multilinePlain — 언어 없는 ``` 여러 줄 글
package hurl

import (
	"slices"
)

// multilinePlain reads the rest of a multiline string without language.
func multilinePlain(r *reader) (Value, *parseError) {
	zeroOrMoreSpaces(r)
	_ = tryLiteral(r, ",")
	attrs, err := multilineAttributes(r)
	if err != nil {
		return Value{}, err
	}
	if err := newline(r); err != nil {
		return Value{}, err
	}
	t, err := multilineContent(r, slices.Contains(attrs, "escape"))
	if err != nil {
		return Value{}, err
	}
	return Value{Kind: KindMultiline, Attributes: attrs, Template: &t}, nil
}
