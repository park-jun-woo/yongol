//ff:type feature=openapi type=model
//ff:what requiredWalker — 스키마를 한 번씩 돌며 properties에 없는 required 이름(OAV-005)을 모은다
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// requiredWalker visits every schema reachable from the document roots
// once (by pointer) and collects the OAV-005 diagnostics of each.
type requiredWalker struct {
	path  string
	seen  map[*openapi3.Schema]bool
	diags []diagnostic.Diagnostic
}
