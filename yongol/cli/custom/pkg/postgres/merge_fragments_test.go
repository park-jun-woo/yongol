//ff:func feature=postgres type=test control=sequence
//ff:what mergeFragments — CREATE 조각을 먼저 등록하고, 앞에 나온 ALTER 조각도 나중에 합치며, nil 조각은 건너뛴다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMergeFragments(t *testing.T) {
	alterPos := diagnostic.Pos{File: "a.sql", Line: 1, Col: 1}
	frags := []fragment{
		{delta: &schema.Table{Schema: "public", Name: "users", Pos: alterPos, Columns: []schema.Column{{Name: "email", NotNull: true}}}},
		{delta: nil},
		{delta: &schema.Table{Schema: "public", Name: "ghost", Pos: alterPos}},
		{create: true, delta: &schema.Table{Schema: "public", Name: "users", PrimaryKey: []string{"id"}, Columns: []schema.Column{{Name: "id"}}}},
		{create: true, delta: &schema.Table{Schema: "public", Name: "users", Pos: diagnostic.Pos{File: "z.sql", Line: 9, Col: 1}}},
		{create: true, delta: &schema.Table{Schema: "public", Name: "accounts"}},
	}
	tables, diags := mergeFragments(frags)
	if len(tables) != 2 || tables[0].Name != "accounts" || tables[1].Name != "users" {
		t.Fatalf("tables = %+v", tables)
	}
	u := tables[1]
	names := []string{u.Columns[0].Name, u.Columns[1].Name}
	if !slices.Equal(names, []string{"id", "email"}) || !u.Columns[0].NotNull {
		t.Errorf("users columns = %+v", u.Columns)
	}
	if len(diags) != 2 || diags[0].Code != schema.CodeDuplicateTable || diags[1].Code != schema.CodeUnknownTable {
		t.Fatalf("diags = %+v", diags)
	}
	if diags[0].Pos.File != "z.sql" || diags[1].Pos != alterPos {
		t.Errorf("diag positions = %+v", diags)
	}
	empty, none := mergeFragments(nil)
	if len(empty) != 0 || none != nil {
		t.Errorf("no fragments: %v %v", empty, none)
	}
}
