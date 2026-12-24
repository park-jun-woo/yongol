//ff:func feature=postgres type=parser control=sequence
//ff:what addTableConstraint — 테이블 수준 제약 하나를 넣고 그 요소 구간을 돌려준다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// addTableConstraint adds a table-level constraint (CREATE TABLE element
// or ALTER TABLE ... ADD CONSTRAINT) to t. The key columns are Keys for
// PRIMARY KEY / UNIQUE and FkAttrs for FOREIGN KEY.
func addTableConstraint(f *sourceFile, t *schema.Table, c *pg.Constraint) element {
	cols := stringList(c.Keys)
	if c.Contype == pg.ConstrType_CONSTR_FOREIGN {
		cols = stringList(c.FkAttrs)
	}
	addConstraint(f, t, c, cols)
	loc := int(c.Location)
	return element{start: loc, end: f.elementEnd(loc), what: "table constraint"}
}
