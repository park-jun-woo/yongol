//ff:func feature=oatg type=test control=sequence
//ff:what bodyInput — nil 본문은 nil, 객체 아닌 본문은 body만, 객체 본문은 allOf 포함 속성
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBodyInput(t *testing.T) {
	arr := &openapi3.Schema{Type: &openapi3.Types{"array"}}
	if bodyInput(nil, "body") != nil || bodyInput(arr, "x") != nil || bodyInput(arr, "body") != arr {
		t.Error("nil or non-object body")
	}
	str := &openapi3.Schema{Type: &openapi3.Types{"string"}}
	obj := &openapi3.Schema{AllOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{Properties: openapi3.Schemas{"note_text": {Value: str}}}}}}
	if bodyInput(obj, "note-text") != str || bodyInput(obj, "body") != nil {
		t.Error("object body")
	}
}
