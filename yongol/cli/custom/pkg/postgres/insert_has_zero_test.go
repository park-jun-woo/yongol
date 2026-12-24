//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what insertHasZero — 열 목록(없으면 테이블 열 순서)에서 그 열 자리 값이 상수 0(문자열 '0', 캐스트 포함)인 VALUES 행이 있을 때만 참인지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestInsertHasZero(t *testing.T) {
	tbl := &schema.Table{Name: "categories", Columns: []schema.Column{{Name: "id"}, {Name: "name"}}}
	cases := []struct {
		sql  string
		want bool
	}{
		{"INSERT INTO categories (id, name) VALUES (0, 'none') ON CONFLICT DO NOTHING;", true},
		{"INSERT INTO categories (name, id) VALUES ('none', 0);", true},
		{"INSERT INTO categories VALUES (0, 'none');", true},
		{"INSERT INTO categories (id, name) VALUES (1, 'a'), (0::bigint, 'none');", true},
		{"INSERT INTO categories (id, name) VALUES (1, 'none');", false},
		{"INSERT INTO categories (name, id) VALUES ('0', 1);", false},
		{"INSERT INTO categories (name) VALUES ('none');", false},
		{"INSERT INTO categories (id, name) SELECT 0, 'none';", false},
		{"INSERT INTO categories (id, name) VALUES ('0', 'none');", true}, // PostgreSQL coerces '0' to 0
		{"INSERT INTO", false},
	}
	for _, c := range cases {
		if got := insertHasZero(c.sql, tbl, "id"); got != c.want {
			t.Errorf("%s: %v, want %v", c.sql, got, c.want)
		}
	}
}
