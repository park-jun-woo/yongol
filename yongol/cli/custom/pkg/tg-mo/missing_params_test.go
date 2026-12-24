//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what missingParams — 인자 없는 narg 아닌 매개변수만 함수 위치로, 매개변수 둘 미만·batch는 판정 안 함
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMissingParams(t *testing.T) {
	c := testCall(schema.CmdOne, []string{"id", "user_id", "note"}, "id")
	c.Query.Params[2].Style = schema.ParamNarg
	got := missingParams("f.md", c)
	if len(got) != 1 || got[0].Pos != (diagnostic.Pos{File: "f.md", Line: 7, Col: 40}) || got[0].Message != "모델.Q supplies no argument for parameter user_id of query Q" {
		t.Fatalf("fire: %+v", got)
	}
	for _, c := range []call{testCall(schema.CmdOne, []string{"id"}), testCall(schema.CmdBatchOne, []string{"a", "b"}), testCall(schema.CmdOne, []string{"a", "b"}, "A", "b")} {
		if got := missingParams("f.md", c); got != nil {
			t.Errorf("no fire: %+v", got)
		}
	}
}
