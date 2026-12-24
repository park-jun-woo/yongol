//ff:func feature=tgpg type=test control=sequence
//ff:what enumValues — 그 열의 enum CHECK 값만 원문 순으로, 식 CHECK·다른 열은 아님
package tgpg

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestEnumValues(t *testing.T) {
	tb := schema.Table{Checks: []schema.Check{{Expr: "length(state) > 0", Column: "state"}, {Column: "state", Values: []string{"a", "b"}}, {Column: "role", Values: []string{"x"}}}}
	if got, ok := enumValues(tb, "state"); !ok || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("state: %v %v", got, ok)
	}
	if _, ok := enumValues(tb, "status"); ok {
		t.Error("no check")
	}
}
