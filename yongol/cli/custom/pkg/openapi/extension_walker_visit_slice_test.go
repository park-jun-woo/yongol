//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.visitSlice — 슬라이스 항목마다 내려간다
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtensionWalkerVisitSlice(t *testing.T) {
	w := newWalker()
	w.visitSlice(reflect.ValueOf(openapi3.Parameters{
		{Value: &openapi3.Parameter{Extensions: map[string]any{"x-yongol-a": 1}}},
		{Value: &openapi3.Parameter{Extensions: map[string]any{"x-yongol-b": 1}}},
	}))
	if len(w.diags) != 2 {
		t.Errorf("got %v", w.diags)
	}
}
