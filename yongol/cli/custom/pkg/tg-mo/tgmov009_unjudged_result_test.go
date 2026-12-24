//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-009 — :one·:execrows 결과를 판정하지 않을 때만, 출력 키 위치로(:many·판정됨·출력 없음·늘 한 행인 SELECT는 아님)
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTgmov009UnjudgedResult(t *testing.T) {
	mk := func(cmd schema.QueryCmd, judged bool) call {
		c := testCall(cmd, nil)
		c.Exec.Outputs = []ast.DoOutput{{Key: "posts", Name: "result", KeySpan: ast.Span{Line: 7, Col: 60}}}
		c.Judged = judged
		return c
	}
	count := mk(schema.CmdOne, false)
	count.Query.SQL, count.Query.Stmt = "SELECT count(*) FROM posts", schema.QueryStmt{Kind: schema.StmtSelect, Columns: []schema.ResultColumn{{Expr: "count(*)"}}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{mk(schema.CmdOne, false), mk(schema.CmdExecRows, false), mk(schema.CmdMany, false), mk(schema.CmdOne, true), testCall(schema.CmdOne, nil), count}}}}
	got := tgmov009UnjudgedResult(in)
	if len(got) != 2 || got[0].Pos.Col != 60 || got[0].Message != `no rejection after 모델.Q judges 맥락["posts"], so query Q (:one) finding or changing no row goes on as a success` {
		t.Fatalf("fire: %+v", got)
	}
}
