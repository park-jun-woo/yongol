//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what extensionWalker.visitStruct — 자기 확장을 검사하고 공개 필드로 내려가며, 확장 값·Origin·비공개 필드로는 내려가지 않는다
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtensionWalkerVisitStruct(t *testing.T) {
	inner := &openapi3.Info{Extensions: map[string]any{"x-yongol-in": 1}}
	op := openapi3.Operation{
		Extensions:   map[string]any{"x-yongol-op": 1, "x-yongol-token-type": "t", "x-free": &openapi3.Info{Extensions: map[string]any{"x-yongol-hidden": 1}}},
		ExternalDocs: &openapi3.ExternalDocs{Extensions: map[string]any{"x-yongol-doc": 1}},
	}
	w := newWalker()
	w.visitStruct(reflect.ValueOf(op))
	w.visitStruct(reflect.ValueOf(struct{ hidden *openapi3.Info }{inner}))
	var msgs []string
	for _, d := range orderDiagnostics(w.diags) {
		msgs = append(msgs, d.Message)
	}
	want := []string{`unknown extension "x-yongol-doc" on ExternalDocs`, `unknown extension "x-yongol-op" on Operation`}
	if !reflect.DeepEqual(msgs, want) {
		t.Errorf("got %v", msgs)
	}
}
