//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-005 — :exec 쿼리 do에 출력이 있을 때만, 첫 출력 키 위치로
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTgmov005ExecOutput(t *testing.T) {
	c := testCall(schema.CmdExec, []string{"id"}, "id")
	c.Exec.Outputs = []ast.DoOutput{{Key: "posts", Name: "result", KeySpan: ast.Span{Line: 7, Col: 60}}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{c, testCall(schema.CmdExec, nil)}}}}
	got := tgmov005ExecOutput(in)
	if len(got) != 1 || got[0].Pos.Col != 60 || got[0].Message != `query Q is :exec and returns nothing, so 모델.Q writes nothing to 맥락["posts"]` {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Calls[0].Query.Cmd = schema.CmdExecRows
	if got := tgmov005ExecOutput(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
