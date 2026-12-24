//ff:func feature=postgres type=test control=sequence
//ff:what foreignKeyTarget — 외래키 열이면 참조 테이블 이름, 아니면 ""
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestForeignKeyTarget(t *testing.T) {
	tbl := &schema.Table{ForeignKeys: []schema.ForeignKey{
		{Columns: []string{"org_id", "user_id"}, RefTable: "members"},
		{Columns: []string{"user_id"}, RefTable: "users"},
	}}
	if got := foreignKeyTarget(tbl, "user_id"); got != "members" {
		t.Errorf("user_id: %q, want the first foreign key's members", got)
	}
	if got := foreignKeyTarget(tbl, "title"); got != "" {
		t.Errorf("title: %q, want none", got)
	}
}
