//ff:func feature=oatg type=test control=sequence
//ff:what shapeLabel — 리터럴, format 있는 형, 형만
package oatg

import "testing"

func TestShapeLabel(t *testing.T) {
	if got := shapeLabel(shape{Type: "string", Literal: true, Value: "x"}); got != `string literal "x"` {
		t.Error(got)
	}
	if got := shapeLabel(shape{Type: "string", Format: "date"}); got != "string (format date)" {
		t.Error(got)
	}
	if got := shapeLabel(shape{Type: "integer"}); got != "integer" {
		t.Error(got)
	}
}
