//ff:func feature=postgres type=parser control=sequence
//ff:what columnRefParts — 열 참조(col, t.col, *, t.*)의 테이블·열 이름과 * 여부를 결과 열에 적는다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// columnRefParts fills Star, Table and Column when the result expression
// is a plain column reference; other expressions leave them empty.
func columnRefParts(ref *pg.ColumnRef, col *schema.ResultColumn) {
	fields := ref.GetFields()
	if len(fields) == 0 {
		return
	}
	lastField := fields[len(fields)-1]
	col.Star = lastField.GetAStar() != nil
	if !col.Star {
		col.Column = lastField.GetString_().GetSval()
	}
	if len(fields) >= 2 {
		col.Table = fields[len(fields)-2].GetString_().GetSval()
	}
}
