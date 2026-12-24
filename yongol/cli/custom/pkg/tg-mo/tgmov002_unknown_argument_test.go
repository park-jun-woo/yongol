//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-002 — 아는 쿼리 호출마다 unmatchedArgs, 모르는 쿼리는 건너뜀
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestTgmov002UnknownArgument(t *testing.T) {
	gone := testCall(schema.CmdOne, nil, "x")
	gone.Query = nil
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{testCall(schema.CmdOne, []string{"a", "b"}, "a", "c"), gone}}}}
	if got := tgmov002UnknownArgument(in); len(got) != 1 {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Calls = in.Docs[0].Calls[1:]
	if got := tgmov002UnknownArgument(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
