//ff:func feature=oatg type=test control=sequence
//ff:what endpointExecs — 함수가 있는 do 문만 묶고 별칭을 패키지 경로로 풀며, op가 nil이면 없음
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestEndpointExecs(t *testing.T) {
	ops := testOps(t)
	d := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost", "`response`.`NoContent` 한다"))
	execs := []ast.Exec{{Kind: ast.RunExec, Case: "c"}, {Kind: ast.DoExec}, {Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}}, {Kind: ast.DoExec, Func: &ast.Ref{Alias: "zz", Name: "F"}}}
	got := endpointExecs(d, &ops[1], execs)
	if len(got) != 2 || got[0].Package != errorsPackage || got[1].Package != "" || got[0].Op != &ops[1] {
		t.Fatalf("%+v", got)
	}
	if endpointExecs(d, nil, execs) != nil {
		t.Fatal("nil op")
	}
}
