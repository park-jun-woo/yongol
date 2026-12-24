//ff:func feature=hurl type=test control=sequence
//ff:what addQueryUse — variable 질의의 글자 이름만 더하고, 다른 질의·인자 없음·자리표시자 이름은 더하지 않는다
package hurl

import "testing"

func TestAddQueryUse(t *testing.T) {
	lit := func(s string) []Value { return []Value{{Template: &Template{Parts: []TemplatePart{{Text: s}}}}} }
	out := map[string]bool{}
	addQueryUse(Query{Type: "variable", Args: lit("a")}, out)
	addQueryUse(Query{Type: "header", Args: lit("b")}, out)
	addQueryUse(Query{Type: "variable"}, out)
	addQueryUse(Query{Type: "variable", Args: []Value{{}}}, out)
	addQueryUse(Query{Type: "variable", Args: []Value{{Template: &Template{Parts: []TemplatePart{{Placeholder: &Placeholder{Name: "c"}}}}}}}, out)
	if len(out) != 1 || !out["a"] {
		t.Errorf("uses = %v", out)
	}
}
