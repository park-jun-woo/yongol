//ff:func feature=hurl type=util control=sequence
//ff:what literalValue — 고정 글 하나를 리터럴 조각 하나짜리 문자열 Value로
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// literalValue makes a string Value of fixed text at pos.
func literalValue(pos diagnostic.Pos, text string) Value {
	return stringValue(Template{Pos: pos, Parts: []TemplatePart{{Text: text}}})
}
