//ff:func feature=postgres type=test control=sequence
//ff:what convertStmts — 문장마다 조각 하나를 원래 순서대로 만들고, 문장이 없으면 빈 목록을 준다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestConvertStmts(t *testing.T) {
	sql := "CREATE TABLE a (id int);\nDROP TABLE x;\nCREATE INDEX ON a (id);\nINSERT INTO a VALUES (1);"
	f := testFile(t, sql)
	tree, err := pg.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	frags := convertStmts(f, tree.Stmts)
	if len(frags) != 4 {
		t.Fatalf("%d fragments", len(frags))
	}
	if !frags[0].create || frags[0].delta.Name != "a" || frags[1].delta != nil {
		t.Errorf("frags[0..1] = %+v, %+v", frags[0], frags[1])
	}
	if len(frags[2].delta.Indexes) != 1 || len(frags[3].delta.Inserts) != 1 {
		t.Errorf("frags[2..3] = %+v, %+v", frags[2].delta, frags[3].delta)
	}
	if len(f.diags) != 1 || f.diags[0].Code != schema.CodeUnsupportedStatement || f.diags[0].Line != 2 {
		t.Errorf("diags = %v", f.diags)
	}

	empty := convertStmts(testFile(t, ""), nil)
	if empty == nil || len(empty) != 0 {
		t.Errorf("no statements: %#v", empty)
	}
}
