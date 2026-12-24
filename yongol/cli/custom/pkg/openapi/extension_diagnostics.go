//ff:func feature=openapi type=parser control=sequence
//ff:what extensionDiagnostics — 문서 전체를 돌며 모르는 x-yongol* 확장을 OAV-002으로
package openapi

import (
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// extensionDiagnostics walks every element of t and reports each x-yongol*
// extension yongol does not know, or that sits on an element it does not
// belong to.
func extensionDiagnostics(path string, t *openapi3.T) []diagnostic.Diagnostic {
	w := &extensionWalker{path: path, seen: map[walkKey]bool{}, known: knownExtensions()}
	w.visit(reflect.ValueOf(t))
	return w.diags
}
