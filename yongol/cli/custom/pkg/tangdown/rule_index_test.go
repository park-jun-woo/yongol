//ff:func feature=tangdown type=test control=sequence
//ff:what ruleIndex — 규칙을 이름으로 찾고 이름이 겹치면 첫 규칙을 고르는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRuleIndex(t *testing.T) {
	a := &ast.Document{Rules: []ast.InlineRule{
		{Name: "주인", Line: 10},
		{Name: "관리자", Line: 11},
		{Name: "주인", Line: 12},
	}}
	idx := ruleIndex(a)
	if len(idx) != 2 {
		t.Fatalf("got %d rules, want 2", len(idx))
	}
	if idx["주인"] != &a.Rules[0] || idx["관리자"] != &a.Rules[1] {
		t.Errorf("index does not point at the first rules: %+v", idx)
	}
}
