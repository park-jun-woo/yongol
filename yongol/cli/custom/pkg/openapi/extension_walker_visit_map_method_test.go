//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.visitMapMethod — Map()이 있는 Paths는 항목으로 내려가고, 없는 요소는 그대로 둔다
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtensionWalkerVisitMapMethod(t *testing.T) {
	paths := openapi3.NewPaths(openapi3.WithPath("/a", &openapi3.PathItem{Extensions: map[string]any{"x-yongol-p": 1}}))
	w := newWalker()
	w.visitMapMethod(reflect.ValueOf(paths))
	w.visitMapMethod(reflect.ValueOf(&openapi3.Info{Extensions: map[string]any{"x-yongol-i": 1}}))
	if len(w.diags) != 1 || w.diags[0].Message != `unknown extension "x-yongol-p" on PathItem` {
		t.Errorf("got %v", w.diags)
	}
}
