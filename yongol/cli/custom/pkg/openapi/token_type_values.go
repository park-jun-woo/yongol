//ff:func feature=openapi type=rule control=iteration dimension=2
//ff:what tokenTypeValues — operation의 x-yongol-token-type 값이 access·mfa_pending·mfa_setup이 아니면 OAV-009
package openapi

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tokenTypeValues reports each operation whose x-yongol-token-type is not
// one of the token types the generated middleware knows: no token could
// call it, or, without two-factor login, every access token would.
func tokenTypeValues(path string, t *openapi3.T) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, key := range pathKeys(t) {
		ops := t.Paths.Value(key).Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			v, declared := ops[method].Extensions[tokenTypeKey]
			if !declared || v == tokenTypeAccess || v == tokenTypePending || v == tokenTypeSetup {
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{
				Pos: tokenTypePos(path, ops[method]), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeTokenType,
				Message: fmt.Sprintf("%s of %s %s is %v, which is no token type", tokenTypeKey, method, key, v),
				Advice:  "Write access, mfa_pending (the second login step) or mfa_setup (enrollment), or remove the key: without it the operation takes an access token",
			})
		}
	}
	return diags
}
