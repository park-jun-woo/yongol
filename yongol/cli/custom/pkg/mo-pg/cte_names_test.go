//ff:func feature=mopg type=test control=sequence
//ff:what cteNames — WITH 멤버 이름 집합
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCTENames(t *testing.T) {
	got := cteNames(schema.Query{With: []schema.CTE{{Name: "a"}, {Name: "b"}}})
	if len(got) != 2 || !got["a"] || !got["b"] {
		t.Fatalf("names: %v", got)
	}
}
