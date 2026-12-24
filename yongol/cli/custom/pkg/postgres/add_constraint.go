//ff:func feature=postgres type=parser control=selection
//ff:what addConstraint — PRIMARY KEY·UNIQUE·FOREIGN KEY·CHECK 제약을 테이블에 넣고, 그 밖은 진단한다
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// addConstraint adds a key or CHECK constraint on cols to t. Other
// constraint kinds (EXCLUDE, GENERATED ... STORED, DEFERRABLE, ...) are
// reported.
func addConstraint(f *sourceFile, t *schema.Table, c *pg.Constraint, cols []string) {
	loc := int(c.Location)
	reportOptions(f, loc, "constraint", constraintOptions(c))
	switch c.Contype {
	case pg.ConstrType_CONSTR_PRIMARY:
		addPrimaryKey(f, t, cols, loc)
	case pg.ConstrType_CONSTR_UNIQUE:
		t.Indexes = append(t.Indexes, uniqueConstraintIndex(f, c, cols))
	case pg.ConstrType_CONSTR_FOREIGN:
		t.ForeignKeys = append(t.ForeignKeys, foreignKey(f, c, cols))
	case pg.ConstrType_CONSTR_CHECK:
		t.Checks = append(t.Checks, convertCheck(f, c))
	default:
		f.report(loc, schema.CodeUnsupportedClause, "constraint "+strings.TrimPrefix(c.Contype.String(), "CONSTR_")+" is not supported")
	}
}
