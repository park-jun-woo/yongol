//ff:func feature=postgres type=parser control=sequence
//ff:what convertCheck — CHECK 제약을 식 원문과(IN 목록이면) 열·값 목록으로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertCheck converts a CHECK constraint. The expression text comes
// from the source; the enum form is recognised from the AST.
func convertCheck(f *sourceFile, c *pg.Constraint) schema.Check {
	loc := int(c.Location)
	ck := schema.Check{Name: c.Conname, Expr: f.parenExpr(loc), Pos: f.pos(loc)}
	ck.Column, ck.Values = enumCheck(c.RawExpr)
	return ck
}
