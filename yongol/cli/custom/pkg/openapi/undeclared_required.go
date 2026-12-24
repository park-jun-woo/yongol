//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what undeclaredRequired — required에 적은 이름이 그 스키마(allOf로 합친 것·감싼 스키마 포함)의 properties에 없으면 OAV-005
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// undeclaredRequired walks every schema of the document (components, then
// the bodies of each operation, nested properties, items and compositions)
// and reports each required name no property declares. kin-openapi does
// not compare the two lists; the generated types and the Hurl tests then
// disagree on the field.
func undeclaredRequired(path string, t *openapi3.T) []diagnostic.Diagnostic {
	w := &requiredWalker{path: path, seen: map[*openapi3.Schema]bool{}}
	for _, ref := range schemaRoots(t) {
		w.visit(ref, nil)
	}
	return w.diags
}
