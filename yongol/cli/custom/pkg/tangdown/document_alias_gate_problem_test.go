//ff:func feature=tangdown type=test control=sequence
//ff:what Document.aliasGateProblem — 별칭 없는 조건은 "", 자원 문서·.. 아닌 별칭·긍정 조건·거절 아닌 do·전이의 409 아닌 거절을 차례로 가르고 맞는 관문은 ""
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentAliasGateProblem(t *testing.T) {
	reject := &ast.Ref{Alias: "error", Name: rejectFunc}
	code := func(v string) []ast.DoArg { return []ast.DoArg{{Name: rejectCode, Kind: ast.NumberArg, Value: v}} }
	flow := bindDoc(KindFlow, "op")
	check := func(d *Document, e ast.Exec, want string) {
		t.Helper()
		got := d.aliasGateProblem(e)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("aliasGateProblem(%+v) = %q, want %q", e, got, want)
		}
	}
	check(flow, ast.Exec{Node: "편집 권한", Unless: true, Func: reject, Args: code("403")}, "")
	check(bindDoc(KindResource, "things"), ast.Exec{Node: "x", NodeAlias: "자원", Unless: true, Func: reject, Args: code("403")}, "only a flow document")
	check(flow, ast.Exec{Node: "x", NodeAlias: "외부", Unless: true, Func: reject, Args: code("403")}, `alias "외부" is not the resource documents' package`)
	check(flow, ast.Exec{Node: "x", NodeAlias: "자원", Func: reject, Args: code("403")}, "{code: <status>,")
	check(flow, ast.Exec{Node: "a → b", NodeAlias: "자원", Unless: true, Func: &ast.Ref{Alias: "외부", Name: "Log"}}, "{code: 409,")
	check(flow, ast.Exec{Node: "a → b", NodeAlias: "자원", Unless: true, Func: reject, Args: code("403")}, `refuses with code "403", want 409`)
	check(flow, ast.Exec{Node: "a → b", NodeAlias: "자원", Unless: true, Func: reject, Args: code("409")}, "")
	check(flow, ast.Exec{Node: "a → b", NodeAlias: "자원", Unless: true, Func: reject, Args: code("400")}, "")
	check(flow, ast.Exec{Node: "편집 권한", NodeAlias: "자원", Unless: true, Func: reject, Args: code("401")}, "")
}
