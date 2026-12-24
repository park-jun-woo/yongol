//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what addConstraint — PRIMARY KEY·UNIQUE·FOREIGN KEY·CHECK는 테이블에 넣고, 미지원 절과 EXCLUDE 같은 제약은 진단한다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddConstraint(t *testing.T) {
	cases := []struct {
		name, sql string
		cols      []string
		check     func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic)
	}{
		{"primary key with DEFERRABLE", "CREATE TABLE t (a int,\n  PRIMARY KEY (a) DEFERRABLE)", []string{"a"}, func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic) {
			want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}, Code: schema.CodeUnsupportedClause, Message: "DEFERRABLE in constraint is not supported"}
			if !slices.Equal(tb.PrimaryKey, []string{"a"}) || len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(want)) {
				t.Errorf("pk=%v diags=%v", tb.PrimaryKey, diags)
			}
		}},
		{"unique", "CREATE TABLE t (a int, CONSTRAINT uq UNIQUE (a))", []string{"a"}, func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic) {
			if len(tb.Indexes) != 1 || tb.Indexes[0].Name != "uq" || !tb.Indexes[0].Unique || len(diags) != 0 {
				t.Errorf("indexes=%+v diags=%v", tb.Indexes, diags)
			}
		}},
		{"foreign key", "CREATE TABLE t (a int, FOREIGN KEY (a) REFERENCES u)", []string{"a"}, func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic) {
			if len(tb.ForeignKeys) != 1 || tb.ForeignKeys[0].RefTable != "u" || !slices.Equal(tb.ForeignKeys[0].Columns, []string{"a"}) || len(diags) != 0 {
				t.Errorf("fks=%+v diags=%v", tb.ForeignKeys, diags)
			}
		}},
		{"check", "CREATE TABLE t (a int, CHECK (a > 0))", nil, func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic) {
			if len(tb.Checks) != 1 || tb.Checks[0].Expr != "a > 0" || len(diags) != 0 {
				t.Errorf("checks=%+v diags=%v", tb.Checks, diags)
			}
		}},
		{"exclude is reported", "CREATE TABLE t (a int, EXCLUDE USING gist (a WITH =))", nil, func(t *testing.T, tb *schema.Table, diags []diagnostic.Diagnostic) {
			want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 24}, Code: schema.CodeUnsupportedClause, Message: "constraint EXCLUSION is not supported"}
			if len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(want)) || len(tb.PrimaryKey)+len(tb.Indexes)+len(tb.ForeignKeys)+len(tb.Checks) != 0 {
				t.Errorf("table=%+v diags=%v", *tb, diags)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			elts, tb := raw.Stmt.GetCreateStmt().TableElts, &schema.Table{Name: "t"}
			addConstraint(f, tb, elts[len(elts)-1].GetConstraint(), tc.cols)
			tc.check(t, tb, f.diags)
		})
	}
}
