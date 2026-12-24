//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what stepInto — 닫힌 객체의 이름·배열의 번호는 들어가고, 없는 이름·배열·스칼라의 이름·닫힌 객체의 번호는 거짓, 열린 스키마는 멈춘다
package huoa

import "testing"

func TestStepInto(t *testing.T) {
	obj := `{"type": "object", "properties": {"a": {"type": "string"}}}`
	arr := `{"type": "array", "items": {"type": "integer"}}`
	cases := []struct {
		schema   string
		step     pathStep
		reached  bool
		ok, stop bool
	}{
		{obj, pathStep{Name: "a"}, true, true, false},
		{obj, pathStep{Name: "b"}, false, false, false},
		{obj, pathStep{Index: true}, false, false, false},
		{arr, pathStep{Index: true}, true, true, false},
		{arr, pathStep{Name: "a"}, false, false, false},
		{`{"type": "array"}`, pathStep{Index: true}, false, true, true},
		{`{"type": "string"}`, pathStep{Name: "a"}, false, false, false},
		{`{"type": "string"}`, pathStep{Index: true}, false, false, false},
		{`{"type": "object"}`, pathStep{Name: "a"}, false, true, true},
		{`{}`, pathStep{Index: true}, false, true, true},
		{`{"properties": {"a": {}}, "additionalProperties": true}`, pathStep{Name: "b"}, false, true, true},
	}
	for _, c := range cases {
		next, ok, stop := stepInto(schemaOf(t, c.schema), c.step)
		if (next != nil) != c.reached || ok != c.ok || stop != c.stop {
			t.Errorf("%s %+v: %v %v %v", c.schema, c.step, next != nil, ok, stop)
		}
	}
}
