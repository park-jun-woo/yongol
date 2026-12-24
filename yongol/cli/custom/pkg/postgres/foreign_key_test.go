//ff:func feature=postgres type=test control=sequence
//ff:what foreignKey — 이름·참조 schema·테이블·열·ON DELETE/UPDATE·위치를 옮기고, 생략한 참조 열과 동작은 비우거나 NO ACTION으로
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestForeignKey(t *testing.T) {
	f, raw := testStmt(t, "CREATE TABLE t (a int, b int,\n  CONSTRAINT fk FOREIGN KEY (a, b) REFERENCES s.u (x, y) ON DELETE CASCADE ON UPDATE SET NULL)")
	c := raw.Stmt.GetCreateStmt().TableElts[2].GetConstraint()
	fk := foreignKey(f, c, stringList(c.FkAttrs))
	want := schema.ForeignKey{Name: "fk", RefSchema: "s", RefTable: "u", OnDelete: schema.FKCascade, OnUpdate: schema.FKSetNull,
		Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}}
	if fk.Name != want.Name || fk.RefSchema != want.RefSchema || fk.RefTable != want.RefTable || fk.OnDelete != want.OnDelete || fk.OnUpdate != want.OnUpdate || fk.Pos != want.Pos {
		t.Errorf("fk = %+v", fk)
	}
	if !slices.Equal(fk.Columns, []string{"a", "b"}) || !slices.Equal(fk.RefColumns, []string{"x", "y"}) {
		t.Errorf("columns %v -> %v", fk.Columns, fk.RefColumns)
	}

	f2, raw2 := testStmt(t, "CREATE TABLE t (a int REFERENCES u)")
	c2 := raw2.Stmt.GetCreateStmt().TableElts[0].GetColumnDef().Constraints[0].GetConstraint()
	fk2 := foreignKey(f2, c2, []string{"a"})
	if fk2.Name != "" || fk2.RefSchema != "public" || fk2.RefTable != "u" || len(fk2.RefColumns) != 0 || fk2.OnDelete != schema.FKNoAction || fk2.OnUpdate != schema.FKNoAction {
		t.Errorf("inline fk = %+v", fk2)
	}
	if fk2.Pos != (diagnostic.Pos{File: "t.sql", Line: 1, Col: 23}) || len(f2.diags) != 0 {
		t.Errorf("inline fk pos = %+v diags=%v", fk2.Pos, f2.diags)
	}
}
