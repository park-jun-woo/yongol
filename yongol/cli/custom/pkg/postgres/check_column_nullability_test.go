//ff:func feature=postgres type=test control=sequence
//ff:what checkColumnNullability — NOT NULL도 @nullable도 아닌 열(외래키 열은 그렇다고 적어)만 PGV-009로 진단하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckColumnNullability(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: line, Col: 3} }
	good := &schema.Table{Name: "posts", Columns: []schema.Column{
		{Name: "id", Pos: p(2), NotNull: true}, {Name: "memo", Pos: p(3), Nullable: true},
	}}
	if got := checkColumnNullability(good); got != nil {
		t.Errorf("good table: %v", got)
	}
	bad := &schema.Table{Name: "posts",
		Columns:     []schema.Column{{Name: "id", Pos: p(2), NotNull: true}, {Name: "title", Pos: p(3)}, {Name: "user_id", Pos: p(4)}},
		ForeignKeys: []schema.ForeignKey{{Columns: []string{"user_id"}, RefTable: "users"}},
	}
	want := filledDiags([]diagnostic.Diagnostic{
		{Pos: p(3), Code: schema.CodeColumnNullability, Message: "column title of table posts is neither NOT NULL nor marked -- @nullable"},
		{Pos: p(4), Code: schema.CodeColumnNullability, Message: "foreign key column user_id (to users) of table posts is neither NOT NULL nor marked -- @nullable"},
	})
	if got := checkColumnNullability(bad); !equalDiags(got, want) {
		t.Errorf("bad table: %v", got)
	}
}
