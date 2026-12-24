//ff:func feature=hurl type=test control=sequence
//ff:what literalText — 글자 조각을 이어 붙이고, 자리표시자가 있으면 거짓
package hurl

import "testing"

func TestLiteralText(t *testing.T) {
	if s, ok := literalText(Template{Parts: []TemplatePart{{Text: "a"}, {Text: "b"}}}); !ok || s != "ab" {
		t.Errorf("literal: %q %v", s, ok)
	}
	if s, ok := literalText(Template{Parts: []TemplatePart{{Text: "a"}, {Placeholder: &Placeholder{Name: "x"}}}}); ok || s != "" {
		t.Errorf("placeholder: %q %v", s, ok)
	}
}
