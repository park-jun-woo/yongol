//ff:func feature=manifest type=test control=sequence
//ff:what nodeOf — Specs에서 node를 찾고 없으면 빈 node
package manifest

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestNodeOf(t *testing.T) {
	other := tangine.NewStringListSpec("x", []string{"a"})
	n := node{Kind: kindRule, Name: "MFV-006"}
	if got := nodeOf(tangine.Backing{other, n}); got != n {
		t.Errorf("got %+v, want %+v", got, n)
	}
	if got := nodeOf(tangine.Backing{other}); got != (node{}) {
		t.Errorf("got %+v, want zero", got)
	}
}
