//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-001 — 모델 호출 중 쿼리를 못 찾은 것만, 함수 위치로
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTgmov001UnknownQuery(t *testing.T) {
	gone := testCall(schema.CmdOne, nil)
	gone.Query = nil
	other := call{Exec: ast.Exec{Func: &ast.Ref{Alias: "response", Name: "JSON"}}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{testCall(schema.CmdOne, nil), gone, other}}}}
	got := tgmov001UnknownQuery(in)
	if len(got) != 1 || got[0].Pos.Col != 40 || got[0].Message != "모델.Q names no model query of any database" {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Calls = []call{testCall(schema.CmdOne, nil), other}
	if got := tgmov001UnknownQuery(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
