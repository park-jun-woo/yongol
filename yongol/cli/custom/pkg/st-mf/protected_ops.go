//ff:func feature=stmf type=util control=iteration dimension=2
//ff:what protectedOps — OpenAPI 문서에서 실효 보안이 비지 않은 op 이름 집합(생성된 클라이언트가 토큰을 붙이는 op)
package stmf

import "github.com/park-jun-woo/yongol/pkg/openapi"

// protectedOps returns the operationIds of doc whose effective security,
// the operation's own when written (even security: []) and the document's
// otherwise, is not empty: the generated backend asks a token for them and
// the generated client sends one. A nil document or one without a model
// gives none.
func protectedOps(doc *openapi.Document) map[string]bool {
	out := map[string]bool{}
	if doc == nil || doc.T == nil || doc.T.Paths == nil {
		return out
	}
	for _, item := range doc.T.Paths.Map() {
		for _, op := range item.Operations() {
			sec := doc.T.Security
			if op.Security != nil {
				sec = *op.Security
			}
			if len(sec) > 0 {
				out[op.OperationID] = true
			}
		}
	}
	return out
}
