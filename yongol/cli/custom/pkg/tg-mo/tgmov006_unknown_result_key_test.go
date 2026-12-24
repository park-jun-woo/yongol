//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-006 — 모델 결과만 쓴 키 아래 결과에 없는 열을 읽는 경로만, 경로 위치로. 한 단계·모르는 키·Opaque 키는 아님
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgmov006UnknownResultKey(t *testing.T) {
	at := diagnostic.Pos{File: "f.md", Line: 9, Col: 3}
	c := testCall(schema.CmdOne, []string{"id"}, "id")
	c.Query.Stmt.Columns = []schema.ResultColumn{{Column: "id"}, {Column: "title"}}
	c.Exec.Outputs = []ast.DoOutput{{Key: "posts", Name: "result"}}
	other := call{Exec: ast.Exec{Outputs: []ast.DoOutput{{Key: "x", Name: "token"}}}}
	refs := []tangdown.Reference{{Steps: []string{"posts", "titel"}, Pos: at}, {Steps: []string{"posts", "title"}}, {Steps: []string{"posts"}}, {Steps: []string{"x", "y"}}, {Steps: []string{"request", "id"}}}
	in := &input{Docs: []document{{Path: "f.md", Calls: []call{c, other}, Refs: refs}}}
	got := tgmov006UnknownResultKey(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != `맥락["posts"]["titel"] reads titel from the result of Q, which has no such column (result keys: id, title)` {
		t.Fatalf("fire: %+v", got)
	}
	in.Docs[0].Refs = refs[1:]
	if got := tgmov006UnknownResultKey(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
