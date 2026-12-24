//ff:func feature=postgres type=test control=sequence
//ff:what applyAnnotation — 요소 종류별로 열(index 번째)·테이블·INSERT(index 번째)에 적용하고, @rename to= 불일치를 진단하며, 표시를 받지 않는 요소는 그대로 둔다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestApplyAnnotation(t *testing.T) {
	f := testFile(t, "-- @rename\n-- @rename")
	tbl := &schema.Table{
		Name:    "users",
		Columns: []schema.Column{{Name: "id"}, {Name: "email"}},
		Inserts: []schema.Insert{{SQL: "a"}, {SQL: "b"}},
	}
	rename := func(to string, offset int) annotation {
		return annotation{tag: "rename", args: map[string]string{"from": "old", "to": to}, offset: offset}
	}

	applyAnnotation(f, element{kind: elemColumn, table: tbl, index: 1}, rename("mail", 3))
	applyAnnotation(f, element{kind: elemTable, table: tbl}, rename("people", 14))
	applyAnnotation(f, element{kind: elemInsert, table: tbl, index: 1}, annotation{tag: "sentinel"})
	applyAnnotation(f, element{kind: elemOther, table: tbl}, rename("x", 3))

	if tbl.Columns[0].RenameFrom != "" || tbl.Columns[1].RenameFrom != "old" {
		t.Errorf("column rename: %q %q", tbl.Columns[0].RenameFrom, tbl.Columns[1].RenameFrom)
	}
	if tbl.RenameFrom != "old" {
		t.Errorf("table rename = %q", tbl.RenameFrom)
	}
	if tbl.Inserts[0].Sentinel || !tbl.Inserts[1].Sentinel {
		t.Errorf("sentinel = %v %v", tbl.Inserts[0].Sentinel, tbl.Inserts[1].Sentinel)
	}
	want := []string{
		"1:4 PGP-006 @rename to=mail does not match the annotated name email",
		"2:4 PGP-006 @rename to=people does not match the annotated name users",
	}
	if d := diagLines(f.diags); !slices.Equal(d, want) {
		t.Errorf("diags:\n%q\nwant\n%q", d, want)
	}
}
