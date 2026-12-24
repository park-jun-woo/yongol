//ff:func feature=postgres type=parser control=sequence
//ff:what addColumn — 열 정의 하나를 테이블에 넣고(타입·제약) 그 요소 구간을 돌려준다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// addColumn appends the column defined by cd to t, applies its inline
// constraints, and returns the column's source element.
func addColumn(f *sourceFile, t *schema.Table, cd *pg.ColumnDef) element {
	loc := int(cd.Location)
	col := convertTypeName(f, cd.TypeName)
	col.Name = cd.Colname
	col.Pos = f.pos(loc)
	what := "column " + cd.Colname
	reportOptions(f, loc, what, columnOptions(cd))
	t.Columns = append(t.Columns, col)
	idx := len(t.Columns) - 1
	applyColumnConstraints(f, t, idx, cd.Constraints)
	return element{start: loc, end: f.elementEnd(loc), kind: elemColumn, table: t, index: idx, what: what}
}
