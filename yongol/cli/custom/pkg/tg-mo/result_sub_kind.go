//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what resultSubKind — :one 결과 행의 하위 키 sub의 값 꼴(맞는 결과 열이 꼭 하나일 때만)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// resultSubKind returns the value kind a :one result of q writes under
// the kebab-case key sub: the kind of the one result column named sub;
// valueUnknown when none or several match.
func resultSubKind(q *schema.Query, tables []schema.Table, sub string) valueKind {
	opaque := queryOpaque(q)
	var out []valueKind
	for _, c := range q.Stmt.Columns {
		out = append(out, resultMatches(q, tables, c, sub, opaque)...)
	}
	if len(out) != 1 {
		return valueUnknown
	}
	return out[0]
}
