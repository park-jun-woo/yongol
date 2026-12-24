//ff:func feature=mopg type=test control=sequence
//ff:what sensitiveColumns — @sensitive 열 이름만 정의 순
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestSensitiveColumns(t *testing.T) {
	tb := &schema.Table{Columns: []schema.Column{{Name: "id"}, {Name: "b", Sensitive: true}, {Name: "a", Sensitive: true}}}
	if got := sensitiveColumns(tb); len(got) != 2 || got[0] != "b" || got[1] != "a" {
		t.Fatalf("columns: %v", got)
	}
	if got := sensitiveColumns(&schema.Table{}); got != nil {
		t.Fatalf("none: %v", got)
	}
}
