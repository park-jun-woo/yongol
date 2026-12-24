//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.visit — nil 포인터·이미 본 포인터는 건너뛰고 인터페이스·구조체·맵·슬라이스·배열로 내려간다
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtensionWalkerVisit(t *testing.T) {
	op := &openapi3.Operation{Extensions: map[string]any{"x-yongol-a": 1}, Origin: extOrigin(1, "x-yongol-a")}
	w := newWalker()
	w.visit(reflect.ValueOf((*openapi3.Operation)(nil)))
	w.visit(reflect.ValueOf(op))
	w.visit(reflect.ValueOf(op)) // seen: not reported twice
	var iface any = &openapi3.Info{Extensions: map[string]any{"x-yongol-b": 1}, Origin: extOrigin(5, "x-yongol-b")}
	w.visit(reflect.ValueOf(&iface).Elem())
	w.visit(reflect.ValueOf(map[string]*openapi3.Tag{"t": {Extensions: map[string]any{"x-yongol-c": 1}}}))
	w.visit(reflect.ValueOf([1]openapi3.Server{{Extensions: map[string]any{"x-yongol-d": 1}}}))
	w.visit(reflect.ValueOf(3))
	got := diagLines(orderDiagnostics(w.diags))
	want := []string{"0:0 OAV-002", "0:0 OAV-002", "2:3 OAV-002", "6:3 OAV-002"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", w.diags)
	}
}
