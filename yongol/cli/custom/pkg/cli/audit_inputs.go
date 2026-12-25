//ff:func feature=cli type=util control=iteration dimension=2
//ff:what auditInputs — 업무가 맥락 request·query 필드를 모델 쿼리에 바로 넘기고 그 쿼리가 그대로 저장하는 DDL 열들(DB·스키마·테이블·열 순, 겹침 없음, 증명된 것이 없으면 nil)
package cli

import (
	"cmp"
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// auditInputs returns the DDL columns proven to hold what a user sent: an
// endpoint passes a field of the request or query root directly to a
// yongol/model query, and the query stores that parameter as it is
// (auditWrites). The list is partial: a column whose source is indirect,
// converted or ambiguous is left out. nil when nothing is proven.
func auditInputs(fs *yongol.Fullstack) []auditInput {
	queries := auditQueries(fs)
	found := map[auditInput]bool{}
	for _, doc := range auditDocuments(fs) {
		for _, c := range auditDocumentInputs(doc, queries) {
			found[c] = true
		}
	}
	return slices.SortedFunc(maps.Keys(found), func(a, b auditInput) int {
		return cmp.Or(cmp.Compare(a.Database, b.Database), cmp.Compare(a.Schema, b.Schema),
			cmp.Compare(a.Table, b.Table), cmp.Compare(a.Column, b.Column))
	})
}
