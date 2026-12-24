//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what columnKeys — 별칭 우선 kebab 키, 열 하나면 빈 집합, *·embed·이름 없는 식이면 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestColumnKeys(t *testing.T) {
	keys, ok := columnKeys([]schema.ResultColumn{{Table: "u", Column: "user_id"}, {Expr: "count(*)", Alias: "postCount"}})
	if !ok || len(keys) != 2 || !keys["user-id"] || !keys["post-count"] {
		t.Errorf("columns: %v %v", keys, ok)
	}
	if keys, ok := columnKeys([]schema.ResultColumn{{Expr: "count(*)"}}); !ok || len(keys) != 0 {
		t.Errorf("scalar: %v %v", keys, ok)
	}
	for _, cols := range [][]schema.ResultColumn{{{Star: true}}, {{Column: "id"}, {Star: true, Embed: true}}, {{Column: "id"}, {Expr: "now()"}}, nil} {
		if _, ok := columnKeys(cols); ok {
			t.Errorf("unknown: %+v", cols)
		}
	}
}
