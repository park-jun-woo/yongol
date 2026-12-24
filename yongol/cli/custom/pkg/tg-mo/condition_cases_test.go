//ff:func feature=tgmo type=test control=sequence
//ff:what conditionCases — 조건 사안을 별칭.이름으로
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestConditionCases(t *testing.T) {
	got := conditionCases([]ast.Exec{{Node: "a"}, {Node: "b", NodeAlias: "x"}, {}})
	if len(got) != 2 || !got[".a"] || !got["x.b"] {
		t.Fatalf("cases: %v", got)
	}
}
