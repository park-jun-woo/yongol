//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what insertHasZero — INSERT 원문이 넣는 VALUES 행 가운데 그 열 값이 상수 0인 행이 있는지(열 목록이 없으면 테이블 열 순서)
package postgres

import (
	"slices"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// insertHasZero reports whether the INSERT statement sql into t inserts a
// VALUES row whose value for column is the constant 0 (also 0::type). The
// value's place is the column's place in the INSERT column list, or in
// t's column order when the INSERT has no column list. An INSERT ...
// SELECT, or one that does not parse, has no such row.
func insertHasZero(sql string, t *schema.Table, column string) bool {
	tree, err := pg.Parse(sql)
	if err != nil || len(tree.GetStmts()) != 1 {
		return false
	}
	ins := tree.GetStmts()[0].GetStmt().GetInsertStmt()
	names := make([]string, 0, len(t.Columns))
	for _, c := range t.Columns {
		names = append(names, c.Name)
	}
	if len(ins.GetCols()) > 0 {
		names = names[:0]
		for _, n := range ins.GetCols() {
			names = append(names, n.GetResTarget().GetName())
		}
	}
	at := slices.Index(names, column)
	if at < 0 {
		return false
	}
	return slices.ContainsFunc(ins.GetSelectStmt().GetSelectStmt().GetValuesLists(), func(row *pg.Node) bool {
		items := row.GetList().GetItems()
		return at < len(items) && isZeroConst(items[at])
	})
}
