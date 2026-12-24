//ff:func feature=tangdown type=test control=sequence
//ff:what Document.gateUseProblem — 다른 조건·다른 패키지 사안 조건·긍정 조건·거절 아닌 do는 건너뛰고, 부정 조건 거절이 없거나 상태 코드가 다르면 문구를 내며 빈 코드(일반 공유 판정)는 아무 상태나 받는다
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentGateUseProblem(t *testing.T) {
	reject := &ast.Ref{Alias: "error", Name: "Response"}
	code := func(v string) []ast.DoArg { return []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: v}} }
	d := bindDoc(KindFlow, "Run")
	d.AST.Provides = []ast.Endpoint{{Execs: []ast.Exec{
		{Node: "다른", Unless: true, Func: reject, Args: code("409")},
		{Node: "관문", Func: reject, Args: code("409")},
		{Node: "관문", NodeAlias: "자원", Unless: true, Func: reject, Args: code("409")},
		{Node: "관문", Unless: true, Func: &ast.Ref{Alias: "외부", Name: "Response"}, Args: code("409")},
		{Node: "관문", Unless: true, Func: reject, Args: code("403")},
		{Node: "관문", Unless: true, Func: reject, Args: code("403")},
	}}}
	if got := d.gateUseProblem("관문", "403"); got != "" {
		t.Errorf("gate used right: %q", got)
	}
	if got := d.gateUseProblem("관문", "409"); !strings.Contains(got, `case "관문" refuses with code "403", want 409`) {
		t.Errorf("wrong code: %q", got)
	}
	if got := d.gateUseProblem("관문", ""); got != "" {
		t.Errorf("general shared gate takes any status: %q", got)
	}
	if got := d.gateUseProblem("없음", ""); !strings.Contains(got, "{code: <status>,") {
		t.Errorf("unused general gate: %q", got)
	}
	if got := d.gateUseProblem("없음", "403"); !strings.Contains(got, `case "없음" is not the negated condition of a rejection`) || !strings.Contains(got, "{code: 403,") {
		t.Errorf("unused gate: %q", got)
	}
}
