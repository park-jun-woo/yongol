//ff:func feature=postgres type=parser control=selection
//ff:what applyColumnConstraint — 열 제약 하나 적용(NULL/NOT NULL/DEFAULT/IDENTITY는 열에, 나머지는 테이블에)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// applyColumnConstraint applies one inline constraint of t.Columns[idx].
// NOT NULL is set only from a NOT NULL constraint node. stop bounds the
// DEFAULT expression text.
func applyColumnConstraint(f *sourceFile, t *schema.Table, idx int, c *pg.Constraint, stop int) {
	col := &t.Columns[idx]
	switch c.Contype {
	case pg.ConstrType_CONSTR_NULL:
		// explicit NULL: the column stays nullable
	case pg.ConstrType_CONSTR_NOTNULL:
		col.NotNull = true
	case pg.ConstrType_CONSTR_DEFAULT:
		col.HasDefault = true
		col.Default = f.exprAfter(int(c.Location), pg.Token_DEFAULT, stop)
	case pg.ConstrType_CONSTR_IDENTITY:
		col.NotNull = true
		col.Identity = identityKind(c.GeneratedWhen)
		reportOptions(f, int(c.Location), "identity of column "+col.Name, []option{{len(c.Options) > 0, "sequence options"}})
	default:
		addConstraint(f, t, c, []string{col.Name})
	}
}
