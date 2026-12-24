//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what findSQLCRefs — 토큰을 훑어 $N, @x, sqlc.* 호출을 원문 순으로 모으고 잘못된 sqlc.* 호출은 진단한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// findSQLCRefs walks the scan tokens (comments and string literals are
// single tokens, so nothing inside them is read) and returns every sqlc
// reference in source order. A malformed sqlc.* call is reported and
// left out; it stays in the text as the function call it looks like.
// Each sqlc.embed call is registered as not yet taken by a result column.
func findSQLCRefs(qf *queryFile) []sqlcRef {
	var refs []sqlcRef
	for i := 0; i < len(qf.tokens); {
		ref, next, ok := sqlcRefAt(qf.sourceFile, i)
		i = next
		if !ok {
			continue
		}
		if ref.err != "" {
			qf.report(ref.start, schema.CodeQueryParam, ref.err)
			continue
		}
		if ref.embed {
			qf.embeds[ref.start] = false
		}
		refs = append(refs, ref)
	}
	return refs
}
