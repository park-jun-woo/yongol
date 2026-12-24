//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what ctxKind — 예약 루트 통째는 root, request·query는 업무의 operation(squash 이름), current-claim은 클레임, client ip·user-agent는 문자열, 다른 예약 필드는 모름, 그 밖은 모델 결과
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCtxKind(t *testing.T) {
	in := &input{
		Ops: map[string]opKinds{"GetPost": {
			Request: map[string]valueKind{"postid": valueInteger},
			Query:   map[string]valueKind{"limit": valueInteger, "q": valueString},
		}},
		Claims: map[string]valueKind{"user-id": valueInteger},
	}
	c := testCall(schema.CmdOne, nil)
	c.Endpoint = "GetPost"
	list := &schema.Query{Name: "PostList", Cmd: schema.CmdMany}
	writers := map[string][]*schema.Query{"posts": {list}, "other": {nil}}
	for _, tc := range []struct {
		key, sub string
		want     valueKind
	}{
		{"request", "", valueRoot},
		{"query", "", valueRoot},
		{"current-claim", "", valueRoot},
		{"client", "", valueRoot},
		{"message", "", valueRoot},
		{"request", "post_id", valueInteger},
		{"request", "title", valueUnknown},
		{"query", "q", valueString},
		{"current-claim", "user-id", valueInteger},
		{"current-claim", "role", valueUnknown},
		{"client", "ip", valueString},
		{"client", "user-agent", valueString},
		{"client", "host", valueUnknown},
		{"message", "text", valueUnknown},
		{"posts", "", valueArray},
		{"other", "", valueUnknown},
		{"unwritten", "", valueUnknown},
	} {
		a := ast.DoArg{Kind: ast.CtxArg, Value: tc.key, Sub: tc.sub}
		if got := ctxKind(a, c, writers, in); got != tc.want {
			t.Errorf("%s/%s: got %q, want %q", tc.key, tc.sub, got, tc.want)
		}
	}
	c.Endpoint = ""
	if got := ctxKind(ast.DoArg{Kind: ast.CtxArg, Value: "request", Sub: "post_id"}, c, writers, in); got != valueUnknown {
		t.Errorf("internal body: got %q", got)
	}
}
