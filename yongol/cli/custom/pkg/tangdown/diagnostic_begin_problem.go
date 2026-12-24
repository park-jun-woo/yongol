//ff:func feature=tangdown type=rule control=sequence
//ff:what diagnosticBeginProblem — 진단 시작 시 생성기가 채운 op 전용 요청 목록을 읽는지 검사한다
package tangdown

import (
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func diagnosticBeginProblem(e ast.Exec) string {
	a, _ := execArg(e, "catalog")
	if judge(policy.CheckingYGV033, map[string]any{
		"site": "Begin", "catalogKind": string(a.Kind), "catalogRoot": a.Value, "catalogKey": a.Sub,
	}) {
		return `diagnostic.Begin must read ctx["request"]["catalog"]`
	}
	return ""
}
