//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-004 — 매개변수 하나($N 포함) 쿼리에 인자가 하나가 아닐 때만, 함수 위치로
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestTgmov004SingleParameter(t *testing.T) {
	pos := testCall(schema.CmdOne, nil)
	pos.Query.Params = []schema.QueryParam{{Style: schema.ParamPositional, Number: 1}, {Style: schema.ParamPositional, Number: 1}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{testCall(schema.CmdOne, []string{"id", "id"}, "id", "x"), pos}}}}
	got := tgmov004SingleParameter(in)
	if len(got) != 2 || got[0].Pos.Col != 40 || got[0].Message != "query Q has one parameter, but 모델.Q passes 2 arguments" || got[1].Message != "query Q has one parameter, but 모델.Q passes 0 arguments" {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Calls = []call{testCall(schema.CmdOne, []string{"id"}, "post-id"), testCall(schema.CmdCopyFrom, []string{"id"}), testCall(schema.CmdOne, []string{"a", "b"})}
	if got := tgmov004SingleParameter(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
