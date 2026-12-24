//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what typeMods — 정수 수정자는 목록으로, 정수 상수가 아닌 수정자는 건너뛰며 그 위치에 진단
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTypeMods(t *testing.T) {
	const msg = "type modifier that is not an integer constant is not supported"
	at := func(col int) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: col}, Code: schema.CodeUnsupportedClause, Message: msg}
	}
	cases := []struct {
		sql   string
		mods  []int
		diags []diagnostic.Diagnostic
	}{
		{"CREATE TABLE t (a text)", nil, nil},
		{"CREATE TABLE t (a varchar(255))", []int{255}, nil},
		{"CREATE TABLE t (a numeric(10,2))", []int{10, 2}, nil},
		// Reported at the type name "foo": byte offset 18 → column 19.
		{"CREATE TABLE t (a foo(1,'x',3))", []int{1, 3}, []diagnostic.Diagnostic{at(19)}},
		{"CREATE TABLE t (a foo(1+2))", nil, []diagnostic.Diagnostic{at(19)}},
	}
	for _, c := range cases {
		f, raw := testStmt(t, c.sql)
		tn := raw.Stmt.GetCreateStmt().TableElts[0].GetColumnDef().GetTypeName()
		if got := typeMods(f, tn.GetTypmods(), int(tn.GetLocation())); !slices.Equal(got, c.mods) {
			t.Errorf("%s: mods = %v, want %v", c.sql, got, c.mods)
		}
		if !equalDiags(f.diags, filledDiags(c.diags)) {
			t.Errorf("%s: diags = %+v, want %+v", c.sql, f.diags, c.diags)
		}
	}
}
