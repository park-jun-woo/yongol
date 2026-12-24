//ff:func feature=tgmo type=test control=sequence
//ff:what queryIndex — 모든 DB의 쿼리를 이름으로, 같은 이름은 DB 이름 순 처음 것
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryIndex(t *testing.T) {
	got := queryIndex(map[string][]schema.Query{"b": {{Name: "Q", SQL: "b"}, {Name: "R"}}, "a": {{Name: "Q", SQL: "a"}}})
	if len(got) != 2 || got["Q"].SQL != "a" || got["R"] == nil {
		t.Fatalf("index: %+v", got)
	}
}
