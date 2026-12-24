//ff:func feature=openapi type=test control=sequence
//ff:what extensionWalker.checkExtensions — 확장 필드가 없거나 꺼낼 수 없으면 무시, 알려진 자리·다른 x-*는 통과, 나머지는 키 위치로
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestExtensionWalkerCheckExtensions(t *testing.T) {
	w := newWalker()
	w.checkExtensions(reflect.ValueOf(openapi3.Location{}))
	hidden := struct{ op openapi3.Operation }{openapi3.Operation{Extensions: map[string]any{"x-yongol-h": 1}}}
	w.checkExtensions(reflect.ValueOf(hidden).Field(0))
	op := openapi3.Operation{
		Extensions: map[string]any{"x-yongol-token-type": "t", "x-mine": 1, "x-yongol-new": 1},
		Origin:     extOrigin(7, "x-yongol-new"),
	}
	w.checkExtensions(reflect.ValueOf(op))
	if len(w.diags) != 1 || w.diags[0].Pos != (diagnostic.Pos{File: "f.yaml", Line: 8, Col: 3}) || w.diags[0].Code != CodeUnknownExtension || w.diags[0].Phase != diagnostic.PhaseValidate || w.diags[0].Level != diagnostic.LevelCheck {
		t.Errorf("got %v", w.diags)
	}
}
