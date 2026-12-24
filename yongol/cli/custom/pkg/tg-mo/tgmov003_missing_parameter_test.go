//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-003 — 아는 쿼리 호출마다 missingParams, 모르는 쿼리는 건너뜀
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestTgmov003MissingParameter(t *testing.T) {
	gone := testCall(schema.CmdOne, nil)
	gone.Query = nil
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{testCall(schema.CmdOne, []string{"a", "b"}, "a"), gone}}}}
	if got := tgmov003MissingParameter(in); len(got) != 1 {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Calls = in.Docs[0].Calls[1:]
	if got := tgmov003MissingParameter(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
