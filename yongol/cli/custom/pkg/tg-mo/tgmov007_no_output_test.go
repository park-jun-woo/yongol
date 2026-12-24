//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-007 — 출력 없는 모델 do만(쿼리를 알고 :exec·batch 아님), 부른 함수 위치로
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTgmov007NoOutput(t *testing.T) {
	with := testCall(schema.CmdOne, nil)
	with.Exec.Outputs = []ast.DoOutput{{Key: "posts", Name: "result"}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{testCall(schema.CmdOne, nil), with, testCall(schema.CmdExec, nil), testCall(schema.CmdBatchExec, nil), {Exec: ast.Exec{Func: &ast.Ref{Name: "Q"}}, Model: true}}}}}
	got := tgmov007NoOutput(in)
	if len(got) != 1 || got[0].Pos.Line != 7 || got[0].Pos.Col != 40 || got[0].Message != "모델.Q writes the result of query Q (:one) to no context key, so a missing row or an unchanged row goes unnoticed" {
		t.Fatalf("fire: %+v", got)
	}
}
