//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertAlter — ALTER TABLE은 ADD COLUMN·ADD CONSTRAINT를 조각과 요소로 담고 다른 하위 명령은 진단하며, 테이블 아닌 ALTER는 조각 없이 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertAlter(t *testing.T) {
	cases := []struct {
		name, sql string
		check     func(t *testing.T, f *sourceFile, fr fragment)
	}{
		{"add column and constraint", "-- lead\nALTER TABLE s.t ADD COLUMN c int, ADD CONSTRAINT uq UNIQUE (c), DROP COLUMN d;", func(t *testing.T, f *sourceFile, fr fragment) {
			d := fr.delta
			if fr.create || d == nil || d.Schema != "s" || d.Name != "t" || d.Pos != (diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}) || len(d.Columns) != 1 || d.Columns[0].Name != "c" || len(d.Indexes) != 1 || d.Indexes[0].Name != "uq" {
				t.Fatalf("delta = %+v", d)
			}
			whats := []string{"ALTER TABLE statement", "column c", "table constraint"}
			texts := []string{"ALTER TABLE s.t ADD COLUMN c int, ADD CONSTRAINT uq UNIQUE (c), DROP COLUMN d", "c int", "CONSTRAINT uq UNIQUE (c)"}
			for i, el := range fr.elems {
				if i >= len(whats) || el.what != whats[i] || f.text[el.start:el.end] != texts[i] {
					t.Errorf("elems[%d] = %q %q", i, el.what, f.text[el.start:el.end])
				}
			}
			want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}, Code: schema.CodeUnsupportedClause, Message: "ALTER TABLE t subcommand AT_DropColumn is not supported"}
			if len(fr.elems) != 3 || len(f.diags) != 1 || !diagnostic.Equal(f.diags[0], filledDiag(want)) {
				t.Errorf("elems=%d diags=%v", len(fr.elems), f.diags)
			}
		}},
		{"alter view", "ALTER VIEW v ALTER COLUMN a SET DEFAULT 1", func(t *testing.T, f *sourceFile, fr fragment) {
			want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 1}, Code: schema.CodeUnsupportedStatement, Message: "ALTER OBJECT_VIEW is not supported"}
			if fr.delta != nil || len(fr.elems) != 1 || fr.elems[0].what != "ALTER TABLE statement" || fr.elems[0].end != len(f.text) || len(f.diags) != 1 || !diagnostic.Equal(f.diags[0], filledDiag(want)) {
				t.Errorf("fragment = %+v diags=%v", fr, f.diags)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			start, end := stmtSpan(f, raw)
			tc.check(t, f, convertAlter(f, raw.Stmt.GetAlterTableStmt(), start, end))
		})
	}
}
