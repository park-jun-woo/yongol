//ff:func feature=openapi type=util control=sequence
//ff:what openRestricted — operation이 제한 토큰을 받는다면서 security가 비어 토큰 없이 도는가
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// openRestricted reports whether op of t takes a restricted token though
// its effective security (its own, else the document's) is empty.
func openRestricted(t *openapi3.T, op *openapi3.Operation) bool {
	kind := op.Extensions[tokenTypeKey]
	if kind != tokenTypePending && kind != tokenTypeSetup {
		return false
	}
	security := t.Security
	if op.Security != nil {
		security = *op.Security
	}
	return len(security) == 0
}
