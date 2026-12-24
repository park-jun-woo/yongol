//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertAlterCmd — ADD COLUMN은 열, ADD CONSTRAINT는 제약을 넣고 요소를 돌려주며, 그 밖의 하위 명령은 문장 시작에 진단한다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertAlterCmd(t *testing.T) {
	cases := []struct {
		name, sql  string
		wantOK     bool
		wantWhat   string
		wantTable  func(tb *schema.Table) bool
		wantDiag   string
		wantPosCol int
	}{
		{"add column", "ALTER TABLE t ADD COLUMN c int NOT NULL", true, "column c",
			func(tb *schema.Table) bool {
				return len(tb.Columns) == 1 && tb.Columns[0].Name == "c" && tb.Columns[0].NotNull
			}, "", 0},
		{"add constraint", "ALTER TABLE t ADD PRIMARY KEY (a, b)", true, "table constraint",
			func(tb *schema.Table) bool { return slices.Equal(tb.PrimaryKey, []string{"a", "b"}) }, "", 0},
		{"drop column", "  ALTER TABLE t DROP COLUMN c", false, "",
			func(tb *schema.Table) bool { return len(tb.Columns) == 0 }, "ALTER TABLE t subcommand AT_DropColumn is not supported", 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			tb := &schema.Table{Name: "t"}
			el, ok := convertAlterCmd(f, tb, raw.Stmt.GetAlterTableStmt().Cmds[0].GetAlterTableCmd(), 2)
			want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: tc.wantPosCol}, Code: schema.CodeUnsupportedClause, Message: tc.wantDiag}}
			if ok != tc.wantOK || el.what != tc.wantWhat || !tc.wantTable(tb) || (tc.wantDiag == "") != (len(f.diags) == 0) || tc.wantDiag != "" && !equalDiags(f.diags, filledDiags(want)) {
				t.Errorf("el=%+v ok=%v table=%+v diags=%v", el, ok, *tb, f.diags)
			}
		})
	}
}
