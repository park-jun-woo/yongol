//ff:func feature=mopg type=test control=sequence
//ff:what usedTables — 모든 쿼리의 테이블 참조 키
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestUsedTables(t *testing.T) {
	db := database{Queries: []schema.Query{{Tables: []schema.TableRef{{Name: "a"}}}, {Tables: []schema.TableRef{{Schema: "s", Name: "b"}}}}}
	got := usedTables(db)
	if len(got) != 2 || !got["public.a"] || !got["s.b"] {
		t.Fatalf("used: %v", got)
	}
}
