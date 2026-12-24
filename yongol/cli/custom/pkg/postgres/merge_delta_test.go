//ff:func feature=postgres type=test control=sequence
//ff:what mergeDelta — 조각을 대상 테이블에 덧붙이고, 없는 테이블·두 번째 기본키를 진단한다(첫 기본키 유지)
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMergeDelta(t *testing.T) {
	dpos := diagnostic.Pos{File: "b.sql", Line: 2, Col: 1}
	users := &schema.Table{Schema: "public", Name: "users", Columns: []schema.Column{{Name: "id"}}}
	tables := map[string]*schema.Table{"public.users": users}
	unknown := &schema.Table{Schema: "public", Name: "ghost", Pos: dpos, Columns: []schema.Column{{Name: "x"}}}
	diags := mergeDelta(tables, unknown, nil)
	wantUnknown := diagnostic.Diagnostic{Pos: dpos, Code: schema.CodeUnknownTable, Message: "table public.ghost is not created by any CREATE TABLE"}
	if len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(wantUnknown)) || len(tables) != 1 {
		t.Fatalf("unknown table: %+v", diags)
	}
	add := &schema.Table{Schema: "public", Name: "users", Pos: dpos, PrimaryKey: []string{"id"},
		Columns: []schema.Column{{Name: "email"}}, ForeignKeys: []schema.ForeignKey{{Name: "fk"}},
		Indexes: []schema.Index{{Name: "ix"}}, Checks: []schema.Check{{Name: "ck"}}, Inserts: []schema.Insert{{SQL: "INSERT"}}}
	if diags = mergeDelta(tables, add, nil); diags != nil {
		t.Fatalf("first PK: %v", diags)
	}
	if !slices.Equal(users.PrimaryKey, []string{"id"}) || len(users.Columns) != 2 || users.Columns[1].Name != "email" {
		t.Errorf("merged = %+v", users)
	}
	if users.ForeignKeys[0].Name != "fk" || users.Indexes[0].Name != "ix" || users.Checks[0].Name != "ck" || users.Inserts[0].SQL != "INSERT" {
		t.Errorf("merged parts = %+v", users)
	}
	second := &schema.Table{Schema: "public", Name: "users", Pos: dpos, PrimaryKey: []string{"email"}}
	diags = mergeDelta(tables, second, nil)
	wantPK := diagnostic.Diagnostic{Pos: dpos, Code: schema.CodeDuplicatePrimaryKey, Message: "table public.users already has PRIMARY KEY (id)"}
	if len(diags) != 1 || !diagnostic.Equal(diags[0], filledDiag(wantPK)) || !slices.Equal(users.PrimaryKey, []string{"id"}) {
		t.Errorf("second PK: diags=%+v pk=%v", diags, users.PrimaryKey)
	}
	if diags = mergeDelta(tables, &schema.Table{Schema: "public", Name: "users"}, nil); diags != nil || len(users.PrimaryKey) != 1 {
		t.Errorf("delta without PK: diags=%v pk=%v", diags, users.PrimaryKey)
	}
}
