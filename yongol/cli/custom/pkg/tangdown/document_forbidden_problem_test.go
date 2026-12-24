//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Document.forbiddenProblem — 403 거절이 사안의 부정 조건인지, 그 사안이 권한 관문인지(없는 사안은 tangdown 몫) 가른다
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentForbiddenProblem(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	d.AST.Cases = []ast.Case{
		{Name: "권한 확인", Nodes: []ast.Node{{Name: "p", Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "자원", Name: "편집 권한"}}}},
		{Name: "조직 확인", Nodes: []ast.Node{{Name: "조직 있음", Role: ast.GeneralRule}}},
	}
	check := func(e ast.Exec, want string) {
		t.Helper()
		got := d.forbiddenProblem(e)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("forbiddenProblem(%+v) = %q, want %q", e, got, want)
		}
	}
	check(ast.Exec{}, "is not the negated condition of a case")
	check(ast.Exec{Node: "권한 확인"}, "is not the negated condition of a case")
	check(ast.Exec{Node: "권한 확인", Unless: true}, "")
	check(ast.Exec{Node: "없는 사안", Unless: true}, "")
	check(ast.Exec{Node: "조직 확인", Unless: true}, `case "조직 확인" is not a permission gate`)
}
