//ff:func feature=tgpg type=test control=sequence
//ff:what TGPGV-002 — CHECK 밖 상태마다 사안 위치로. 열 모름·테이블 없음·enum CHECK 없음은 건너뜀
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgpgv002TransitionState(t *testing.T) {
	at := diagnostic.Pos{File: "services/posts.md", Line: 14, Col: 4}
	posts := schema.Table{Name: "posts", Checks: []schema.Check{{Column: "status", Values: []string{"published", "draft"}}}}
	in := &input{Tables: map[string][]schema.Table{"posts": {posts}, "logs": {{Name: "logs"}}}, Transitions: []tangdown.Transition{
		{Table: "posts", Column: "status", From: "draft", To: "public", Pos: at},
		{Table: "posts", From: "x", To: "y"},
		{Table: "gone", Column: "status", From: "x", To: "y"},
		{Table: "logs", Column: "status", From: "x", To: "y"},
	}}
	got := tgpgv002TransitionState(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != `transition draft → public of posts names state "public", which the CHECK of column status does not allow (draft, published)` {
		t.Fatalf("fire: %+v", got)
	}
	in.Transitions[0].To = "published"
	if got := tgpgv002TransitionState(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
