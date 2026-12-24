//ff:func feature=hurl type=test control=sequence
//ff:what addUses — 포인터·슬라이스·구조체를 걸으며 함수 아닌 자리표시자와 variable 질의 이름만 더한다(nil 포인터는 건너뜀)
package hurl

import (
	"reflect"
	"testing"
)

func TestAddUses(t *testing.T) {
	out := map[string]bool{}
	v := []any{
		&Placeholder{Name: "a"},
		Placeholder{Name: "newDate", Function: true},
		(*Value)(nil),
		Query{Type: "variable", Args: []Value{{Template: &Template{Parts: []TemplatePart{{Text: "b"}}}}}},
		JSONValue{Elements: []JSONValue{{Placeholder: &Placeholder{Name: "c"}}}},
		"text", 3,
	}
	addUses(reflect.ValueOf(v), out)
	if len(out) != 3 || !out["a"] || !out["b"] || !out["c"] {
		t.Errorf("uses = %v", out)
	}
}
