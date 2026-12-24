//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what keyWriters — 아는 모델 쿼리가 result를 키에 통째로 쓰면 그 쿼리, :exec·모르는 쿼리·다른 출력 이름·하위 키·다른 함수는 nil, 같은 키에 여러 번 쓰면 그만큼
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestKeyWriters(t *testing.T) {
	with := func(c call, outs ...ast.DoOutput) call {
		c.Exec.Outputs = outs
		return c
	}
	one := with(testCall(schema.CmdOne, nil), ast.DoOutput{Name: "result", Key: "post"})
	again := with(testCall(schema.CmdMany, nil), ast.DoOutput{Name: "result", Key: "post"})
	exec := with(testCall(schema.CmdExec, nil), ast.DoOutput{Name: "result", Key: "done"})
	unknown := with(testCall(schema.CmdOne, nil), ast.DoOutput{Name: "result", Key: "gone"})
	unknown.Query = nil
	other := with(testCall(schema.CmdOne, nil), ast.DoOutput{Name: "token", Key: "token"}, ast.DoOutput{Name: "result", Key: "user", Sub: "row"})
	got := keyWriters(document{Calls: []call{one, again, exec, unknown, other, testCall(schema.CmdOne, nil)}})
	if len(got) != 5 || len(got["post"]) != 2 || got["post"][0] != one.Query || got["post"][1] != again.Query {
		t.Fatalf("post: %v", got)
	}
	for _, key := range []string{"done", "gone", "token", "user"} {
		if len(got[key]) != 1 || got[key][0] != nil {
			t.Errorf("%s: %v", key, got[key])
		}
	}
	if got := keyWriters(document{}); len(got) != 0 {
		t.Errorf("no call: %v", got)
	}
}
