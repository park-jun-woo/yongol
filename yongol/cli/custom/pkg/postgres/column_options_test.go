//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what columnOptions — COLLATE·COMPRESSION·STORAGE·OPTIONS 절이 쓰였을 때만 set으로 표시한다
package postgres

import (
	"slices"
	"testing"
)

func TestColumnOptions(t *testing.T) {
	opts := func(coll, comp, stor, fdw bool) []option {
		return []option{{coll, "COLLATE"}, {comp, "COMPRESSION"}, {stor, "STORAGE"}, {fdw, "OPTIONS"}}
	}
	cases := []struct {
		sql  string
		want []option
	}{
		{"CREATE TABLE t (a text NOT NULL)", opts(false, false, false, false)},
		{"CREATE TABLE t (a text COLLATE \"C\")", opts(true, false, false, false)},
		{"CREATE TABLE t (a text COMPRESSION pglz)", opts(false, true, false, false)},
		{"CREATE TABLE t (a text STORAGE EXTERNAL)", opts(false, false, true, false)},
		{"CREATE FOREIGN TABLE t (a text OPTIONS (column_name 'b')) SERVER s", opts(false, false, false, true)},
		{"CREATE TABLE t (a text STORAGE MAIN COMPRESSION lz4 COLLATE \"C\")", opts(true, true, true, false)},
	}
	for _, c := range cases {
		_, raw := testStmt(t, c.sql)
		cs := raw.Stmt.GetCreateStmt()
		if cs == nil {
			cs = raw.Stmt.GetCreateForeignTableStmt().GetBaseStmt()
		}
		if got := columnOptions(cs.TableElts[0].GetColumnDef()); !slices.Equal(got, c.want) {
			t.Errorf("%s: options = %v, want %v", c.sql, got, c.want)
		}
	}
}
