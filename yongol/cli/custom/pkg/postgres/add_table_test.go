//ff:func feature=postgres type=test control=sequence
//ff:what addTable — 새 테이블은 등록하고, 같은 (schema, 이름)이면 첫 정의를 남긴 채 둘째 위치에 PGV-003 진단을 낸다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddTable(t *testing.T) {
	tables := map[string]*schema.Table{}
	first := &schema.Table{Schema: "public", Name: "users", Pos: diagnostic.Pos{File: "a.sql", Line: 3, Col: 1}}
	diags := addTable(tables, first, nil)
	if diags != nil || tables["public.users"] != first {
		t.Fatalf("first add: diags=%v tables=%v", diags, tables)
	}
	other := &schema.Table{Schema: "auth", Name: "users"}
	if diags = addTable(tables, other, diags); diags != nil || tables["auth.users"] != other {
		t.Fatalf("other schema: diags=%v", diags)
	}
	second := &schema.Table{Schema: "public", Name: "users", Pos: diagnostic.Pos{File: "b.sql", Line: 7, Col: 1}}
	diags = addTable(tables, second, diags)
	want := diagnostic.Diagnostic{Pos: second.Pos, Code: schema.CodeDuplicateTable, Message: "table public.users already created at a.sql:3:1"}
	if len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(want)) {
		t.Errorf("diags = %+v", diags)
	}
	if tables["public.users"] != first || len(tables) != 2 {
		t.Errorf("first definition must win: %v", tables)
	}
}
