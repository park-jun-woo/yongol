//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.visitMap — 맵의 값마다 내려간다
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtensionWalkerVisitMap(t *testing.T) {
	w := newWalker()
	w.visitMap(reflect.ValueOf(openapi3.Schemas{
		"A": {Value: &openapi3.Schema{Extensions: map[string]any{"x-yongol-a": 1}}},
		"B": {Value: &openapi3.Schema{Extensions: map[string]any{"x-yongol-b": 1}}},
	}))
	if len(w.diags) != 2 {
		t.Errorf("got %v", w.diags)
	}
}
