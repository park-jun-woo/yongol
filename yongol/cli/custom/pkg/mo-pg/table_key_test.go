//ff:func feature=mopg type=test control=sequence
//ff:what tableKey — schema가 비면 public, 있으면 그대로
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestTableKey(t *testing.T) {
	if got := tableKey(schema.Table{Name: "a"}); got != "public.a" {
		t.Errorf("default: %s", got)
	}
	if got := tableKey(schema.Table{Schema: "s", Name: "a"}); got != "s.a" {
		t.Errorf("qualified: %s", got)
	}
}
