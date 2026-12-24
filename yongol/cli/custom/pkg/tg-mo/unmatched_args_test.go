//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what unmatchedArgs — squash로 안 맞는 인자만 인자 이름 위치로, 매개변수 하나·$N·copyfrom은 판정 안 함, 매개변수 없으면 모든 인자
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUnmatchedArgs(t *testing.T) {
	got := unmatchedArgs("f.md", testCall(schema.CmdOne, []string{"id", "user_id"}, "id", "userId", "owner-id"))
	if len(got) != 1 || got[0].Pos != (diagnostic.Pos{File: "f.md", Line: 7, Col: 10}) || got[0].Message != "argument owner-id of 모델.Q matches no parameter of query Q (parameters: id, user_id)" {
		t.Fatalf("fire: %+v", got)
	}
	if got := unmatchedArgs("f.md", testCall(schema.CmdMany, nil, "id")); len(got) != 1 || got[0].Message != "argument id of 모델.Q matches no parameter of query Q (the query has no parameters)" {
		t.Fatalf("no params: %+v", got)
	}
	pos := testCall(schema.CmdOne, nil, "x")
	pos.Query.Params = []schema.QueryParam{{Style: schema.ParamPositional, Number: 1}, {Style: schema.ParamPositional, Number: 2}}
	for _, c := range []call{testCall(schema.CmdOne, []string{"id"}, "x"), testCall(schema.CmdCopyFrom, []string{"a", "b"}, "x"), pos} {
		if got := unmatchedArgs("f.md", c); got != nil {
			t.Errorf("not judged: %+v", got)
		}
	}
}
