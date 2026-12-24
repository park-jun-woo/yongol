//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertQueryStmt — SELECT·INSERT·UPDATE·DELETE를 종류·대상·FROM/USING·WHERE·결과 열로 바꾸고, 그 밖 문장은 false
package postgres

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestConvertQueryStmt(t *testing.T) {
	sql := "SELECT a FROM t WHERE a > 0;\n" +
		"INSERT INTO s.u (a) VALUES (1) RETURNING id;\n" +
		"UPDATE u SET a = 1 FROM v WHERE u.id = v.id RETURNING a, b;\n" +
		"DELETE FROM d USING e, f;\n" +
		"CREATE TABLE x (a int);\n"
	qf, stmts := testQueryFile(t, sql)
	cases := []struct {
		kind   schema.StatementKind
		target string // schema.name:line:col of Target, "" when nil
		from   string
		where  bool
		cols   string
		ok     bool
	}{
		{schema.StmtSelect, "", "t", true, "a", true},
		{schema.StmtInsert, "s.u:2:13", "", false, "id", true},
		{schema.StmtUpdate, ".u:3:8", "v", true, "a,b", true},
		{schema.StmtDelete, ".d:4:13", "e,f", false, "", true},
		{"", "", "", false, "", false},
	}
	for i, tc := range cases {
		got, ok := convertQueryStmt(qf, stmts[i].Stmt)
		target := ""
		if got.Target != nil {
			target = fmt.Sprintf("%s.%s:%d:%d", got.Target.Schema, got.Target.Name, got.Target.Pos.Line, got.Target.Pos.Col)
		}
		var from, cols []string
		for _, r := range got.From {
			from = append(from, r.Name)
		}
		for _, c := range got.Columns {
			cols = append(cols, c.Expr)
		}
		if ok != tc.ok || got.Kind != tc.kind || target != tc.target || strings.Join(from, ",") != tc.from ||
			got.Where != tc.where || strings.Join(cols, ",") != tc.cols || got.SetOp != "" || got.Limit {
			t.Errorf("stmt %d: got %+v ok=%v, want %+v", i, got, ok, tc)
		}
	}
	if len(qf.diags) != 0 {
		t.Errorf("diags = %v", diagLines(qf.diags))
	}
}
