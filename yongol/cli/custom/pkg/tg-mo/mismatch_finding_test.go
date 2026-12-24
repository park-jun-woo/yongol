//ff:func feature=tgmo type=test control=sequence
//ff:what mismatchFinding — 인자 값 위치(범위가 없으면 do 줄·열)에, 꼴 불일치는 값 꼴과 매개변수 꼴을, 예약 루트 통째는 따로 알린다
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestMismatchFinding(t *testing.T) {
	c := testCall(schema.CmdOne, []string{"id"})
	a := ast.DoArg{Name: "id", Kind: ast.CtxArg, Value: "request", Sub: "id", ValueSpan: ast.Span{Line: 7, Col: 14}}
	got := mismatchFinding("f.md", c, a, "id", targetInteger, valueString)
	if got.Pos.File != "f.md" || got.Pos.Line != 7 || got.Pos.Col != 14 {
		t.Errorf("pos: %+v", got.Pos)
	}
	if want := `argument id of 모델.Q is 맥락["request"]["id"] (string), but parameter id of query Q takes integer`; got.Message != want {
		t.Errorf("message: %s", got.Message)
	}
	if got.Advice == "" {
		t.Error("no advice")
	}
	root := ast.DoArg{Name: "data", Kind: ast.CtxArg, Value: "request"}
	got = mismatchFinding("f.md", c, root, "data", targetJSON, valueRoot)
	if got.Pos.Line != 7 || got.Pos.Col != 4 {
		t.Errorf("root pos: %+v", got.Pos)
	}
	if want := `argument data of 모델.Q passes the whole reserved root 맥락["request"] to parameter data of query Q`; got.Message != want {
		t.Errorf("root message: %s", got.Message)
	}
	if want := `Pass the one field the parameter takes (맥락["request"]["<field>"]), never a whole reserved root`; got.Advice != want {
		t.Errorf("root advice: %s", got.Advice)
	}
}
