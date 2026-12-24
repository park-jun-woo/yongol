//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what indexParts — 인덱스 키 목록을 AST의 키와 괄호 안 원문 구간으로 짝지어 읽는다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// indexParts pairs each IndexElem of s with its source text: the
// comma-separated items of the first parenthesised list after the table
// name. It returns the parts and the index of the token that closed the
// list.
func indexParts(f *sourceFile, s *pg.IndexStmt) ([]schema.IndexPart, int) {
	stop := f.findToken(f.tokenAt(int(s.Relation.GetLocation())), pg.Token_ASCII_40)
	parts := make([]schema.IndexPart, 0, len(s.IndexParams))
	for _, n := range s.IndexParams {
		if stop >= len(f.tokens) {
			break
		}
		from := f.tokenAt(int(f.tokens[stop].End))
		last, next := f.scanSpan(from, len(f.text))
		parts = append(parts, schema.IndexPart{Column: n.GetIndexElem().GetName(), Source: f.spanText(from, last)})
		stop = next
	}
	return parts, stop
}
