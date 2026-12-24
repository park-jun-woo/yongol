//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what closedProps — 속성과 allOf 부분을 합치고, nil·속성 없음·additionalProperties·oneOf·anyOf(allOf 부분 포함)면 열린 것
package huoa

import "testing"

func TestClosedProps(t *testing.T) {
	props, ok := closedProps(schemaOf(t, `{"properties": {"a": {}}, "allOf": [{"properties": {"b": {}}}]}`))
	if !ok || len(props) != 2 || props["a"] == nil || props["b"] == nil {
		t.Fatalf("merged: %v %v", props, ok)
	}
	for _, src := range []string{
		`{}`,
		`{"type": "object"}`,
		`{"properties": {"a": {}}, "additionalProperties": true}`,
		`{"properties": {"a": {}}, "oneOf": [{}]}`,
		`{"properties": {"a": {}}, "anyOf": [{}]}`,
		`{"properties": {"a": {}}, "allOf": [{"additionalProperties": true}]}`,
	} {
		if _, ok := closedProps(schemaOf(t, src)); ok {
			t.Errorf("%s: closed", src)
		}
	}
	if _, ok := closedProps(nil); ok {
		t.Error("nil: closed")
	}
}
