//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what applyTableAnnotation — 테이블 표시마다 해당 테이블 필드 하나만 바꾸고(인자 값은 그대로), 테이블에 해당 없는 태그는 아무것도 바꾸지 않는다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestApplyTableAnnotation(t *testing.T) {
	type marks struct {
		archived, funcManaged, allowDestructive bool
		renameFrom, dataMigration               string
	}
	cases := []struct {
		tag  string
		args map[string]string
		want marks
	}{
		{"archived", nil, marks{archived: true}},
		{"func-managed", nil, marks{funcManaged: true}},
		{"allow_destructive", nil, marks{allowDestructive: true}},
		{"rename", map[string]string{"from": "people"}, marks{renameFrom: "people"}},
		{"data_migration", map[string]string{"file": "migrations/users.sql"}, marks{dataMigration: "migrations/users.sql"}},
		{"nullable", nil, marks{}},
	}
	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			tbl := &schema.Table{Name: "users"}
			applyTableAnnotation(tbl, annotation{tag: c.tag, args: c.args})
			got := marks{tbl.Archived, tbl.FuncManaged, tbl.AllowDestructive, tbl.RenameFrom, tbl.DataMigration}
			if got != c.want || tbl.Name != "users" {
				t.Errorf("got %+v (name %q) want %+v", got, tbl.Name, c.want)
			}
		})
	}
}
