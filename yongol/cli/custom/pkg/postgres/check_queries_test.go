//ff:func feature=postgres type=test control=sequence
//ff:what checkQueries — 쿼리마다 네 검사를 모두 돌려 바른 쿼리는 진단이 없고 틀린 쿼리는 코드마다 하나씩 나오는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckQueries(t *testing.T) {
	good := []schema.Query{
		{Name: "UserList", Cmd: schema.CmdMany, Stmt: schema.QueryStmt{Kind: schema.StmtSelect, Limit: true}},
		{Name: "UserDelete", Cmd: schema.CmdExec, Stmt: schema.QueryStmt{Kind: schema.StmtDelete, Where: true}},
	}
	if got := checkQueries(good); got != nil {
		t.Errorf("good: %v", got)
	}
	bad := []schema.Query{
		{Name: "user_purge", Cmd: schema.CmdExec, Stmt: schema.QueryStmt{Kind: schema.StmtDelete, Columns: []schema.ResultColumn{{Expr: "id"}}}},
		{Name: "UserAll", Cmd: schema.CmdMany, Stmt: schema.QueryStmt{Kind: schema.StmtSelect}},
	}
	var codes []string
	for _, d := range checkQueries(bad) {
		codes = append(codes, d.Code)
	}
	want := []string{schema.CodeQueryNoWhere, schema.CodeQueryNameCase, schema.CodeQueryExecRows, schema.CodeQueryNoLimit}
	if len(codes) != len(want) {
		t.Fatalf("bad: %v", codes)
	}
	for i := range want {
		if codes[i] != want[i] {
			t.Errorf("bad[%d] = %s, want %s", i, codes[i], want[i])
		}
	}
}
