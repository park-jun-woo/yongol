//ff:func feature=mopg type=util control=sequence
//ff:what starRefs — 결과 *가 덮는 테이블 참조(*는 문장의 테이블 전부, t.*·sqlc.embed(t)는 t)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// starRefs returns the table references the star result column c of st
// expands: every table of the statement for *, the table t names for t.*
// and sqlc.embed(t) (none when t is not a table of the statement).
func starRefs(st schema.QueryStmt, c schema.ResultColumn) []schema.TableRef {
	if c.Table == "" {
		return stmtRefs(st)
	}
	r, ok := resolveQualifier(stmtRefs(st), c.Table)
	if !ok {
		return nil
	}
	return []schema.TableRef{r}
}
