//ff:func feature=postgres type=test control=sequence
//ff:what checkZeroDefaults — DEFAULT 0 외래키의 참조 테이블에 0번 행 INSERT가 없을 때만 PGV-010, 참조 테이블이 없으면 건너뛰는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckZeroDefaults(t *testing.T) {
	tables := func(insert string) []schema.Table {
		cat := schema.Table{Name: "categories", PrimaryKey: []string{"id"}, Columns: []schema.Column{{Name: "id"}, {Name: "name"}}}
		if insert != "" {
			cat.Inserts = []schema.Insert{{SQL: insert}}
		}
		post := schema.Table{Name: "posts",
			Columns:     []schema.Column{{Name: "category_id", Default: "0", Pos: diagnostic.Pos{File: "posts.sql", Line: 3, Col: 5}}, {Name: "tag_id", Default: "0"}},
			ForeignKeys: []schema.ForeignKey{{Columns: []string{"category_id"}, RefTable: "categories"}, {Columns: []string{"tag_id"}, RefTable: "tags"}},
		}
		return []schema.Table{cat, post}
	}
	if got := checkZeroDefaults(tables("INSERT INTO categories (id, name) VALUES (0, 'none') ON CONFLICT DO NOTHING;")); got != nil {
		t.Errorf("row 0 present: %v", got)
	}
	want := filledDiags([]diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "posts.sql", Line: 3, Col: 5}, Code: schema.CodeZeroDefaultNoRow,
		Message: "column category_id of table posts has DEFAULT 0 and references categories, which has no INSERT of the row id = 0"}})
	for _, insert := range []string{"", "INSERT INTO categories (id, name) VALUES (1, 'a');"} {
		if got := checkZeroDefaults(tables(insert)); !equalDiags(got, want) {
			t.Errorf("insert %q: %v", insert, got)
		}
	}
}
