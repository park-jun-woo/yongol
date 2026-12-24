//ff:func feature=postgres type=test control=sequence
//ff:what finalizeTables — 테이블을 (schema, 이름) 순으로 내고, 앞선 진단 뒤에 테이블별 마무리 진단을 그 순서로 붙인다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFinalizeTables(t *testing.T) {
	tables := map[string]*schema.Table{
		"public.users": {Schema: "public", Name: "users", PrimaryKey: []string{"id"}, Columns: []schema.Column{{Name: "id"}}},
		"audit.logs":   {Schema: "audit", Name: "logs", Columns: []schema.Column{{Name: "msg", NotNull: true}, {Name: "msg", NotNull: true}}},
		"public.items": {Schema: "public", Name: "items", PrimaryKey: []string{"gone"}},
	}
	prior := diagnostic.Diagnostic{Code: schema.CodeUnknownTable, Message: "earlier"}
	out, diags := finalizeTables(tables, []diagnostic.Diagnostic{prior})
	if len(out) != 3 || out[0].Name != "logs" || out[1].Name != "items" || out[2].Name != "users" {
		t.Fatalf("order = %+v", out)
	}
	if !out[2].Columns[0].NotNull {
		t.Error("users.id not marked NOT NULL in the returned copy")
	}
	if len(diags) != 3 || !diagnostic.Equal(diags[0], prior) {
		t.Fatalf("diags = %+v", diags)
	}
	if diags[1].Code != schema.CodeDuplicateColumn || diags[2].Message != "PRIMARY KEY column gone is not a column of table items" {
		t.Errorf("diags = %+v", diags)
	}
	empty, none := finalizeTables(map[string]*schema.Table{}, nil)
	if len(empty) != 0 || empty == nil || none != nil {
		t.Errorf("empty map: out=%#v diags=%#v", empty, none)
	}
}
