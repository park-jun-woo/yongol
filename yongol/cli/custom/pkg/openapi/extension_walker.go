//ff:type feature=openapi type=model
//ff:what extensionWalker — kin-openapi 모델을 리플렉션으로 한 번씩 돌며 확장 진단을 모은다
package openapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// extensionWalker visits every kin-openapi element reachable from the
// document once (schemas may be cyclic) and collects OAV-002
// diagnostics.
type extensionWalker struct {
	path  string
	seen  map[walkKey]bool
	known map[string]string // extension key → kin-openapi type it belongs on
	diags []diagnostic.Diagnostic
}
