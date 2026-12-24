//ff:func feature=generate type=util control=iteration dimension=3
//ff:what tokenTypes — 모든 app의 OpenAPI에서 제한 토큰을 받는 op와 그 종류(x-yongol-token-type이 mfa_pending·mfa_setup인 것)
package generate

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// tokenTypes maps the operationIds of docs that declare a restricted token
// in x-yongol-token-type to its type; the others take an access token.
func tokenTypes(docs []*openapi3.T) map[string]string {
	out := map[string]string{}
	for _, doc := range docs {
		for _, item := range doc.Paths.Map() {
			for _, op := range item.Operations() {
				kind, _ := op.Extensions["x-yongol-token-type"].(string)
				if kind == string(manifest.TokenMFAPending) || kind == string(manifest.TokenMFASetup) {
					out[op.OperationID] = kind
				}
			}
		}
	}
	return out
}
