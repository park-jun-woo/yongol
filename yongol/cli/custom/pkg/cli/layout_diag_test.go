//ff:func feature=cli type=test control=sequence
//ff:what layoutDiag — 경로와 문구를 담은 YGP-002 check·parse 진단
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLayoutDiag(t *testing.T) {
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "x/y.md"}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "YGP-002", Message: "m"}
	if got := layoutDiag("x/y.md", "m"); !diagnostic.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
