//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what addTableConstraint — 테이블 수준 PRIMARY KEY는 Keys, FOREIGN KEY는 FkAttrs를 열로 쓰고 요소 구간을 돌려준다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAddTableConstraint(t *testing.T) {
	cases := []struct {
		name, sql, wantText string
		wantPK, wantFK      []string
	}{
		{"primary key", "CREATE TABLE t (a int, b int, PRIMARY KEY (a, b) /* c */)", "PRIMARY KEY (a, b)", []string{"a", "b"}, nil},
		{"foreign key", "CREATE TABLE t (a int,\n  CONSTRAINT fk FOREIGN KEY (a) REFERENCES u (id))", "CONSTRAINT fk FOREIGN KEY (a) REFERENCES u (id)", nil, []string{"a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			elts, tb := raw.Stmt.GetCreateStmt().TableElts, &schema.Table{Name: "t"}
			el := addTableConstraint(f, tb, elts[len(elts)-1].GetConstraint())
			fkOK := tc.wantFK == nil && len(tb.ForeignKeys) == 0 || len(tb.ForeignKeys) == 1 && slices.Equal(tb.ForeignKeys[0].Columns, tc.wantFK)
			if got := f.text[el.start:el.end]; got != tc.wantText || el.what != "table constraint" || el.kind != elemOther || !slices.Equal(tb.PrimaryKey, tc.wantPK) || !fkOK {
				t.Errorf("element %q what=%q kind=%v pk=%v fks=%+v", got, el.what, el.kind, tb.PrimaryKey, tb.ForeignKeys)
			}
		})
	}
}
