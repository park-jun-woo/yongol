//ff:func feature=tgmo type=test control=sequence
//ff:what docMoves — 그 문서에서, 자원 문서의 전이 사안을 판정한 것만
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocMoves(t *testing.T) {
	at := diagnostic.Pos{File: "services/post/A.md"}
	refs := []tangdown.CheckRef{
		{Table: "posts", Kind: tangdown.CaseTransition, To: "b", Pos: at},
		{Table: "posts", Target: "권한", Pos: at},
		{Kind: tangdown.CaseTransition, To: "c", Pos: at},
		{Table: "posts", Kind: tangdown.CaseTransition, To: "d", Pos: diagnostic.Pos{File: "services/post/B.md"}},
	}
	if got := docMoves(refs, at.File); len(got) != 1 || got[0].To != "b" {
		t.Fatalf("got %+v", got)
	}
}
