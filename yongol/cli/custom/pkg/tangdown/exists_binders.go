//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what existsBinders — 조건식 노드 목록에서 존재 한정사 바인더 이름을 모은다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// existsBinders returns the binder names of every exists quantifier in
// exprs.
func existsBinders(exprs []ast.Expr) map[string]bool {
	out := map[string]bool{}
	for _, e := range exprs {
		if x, ok := e.(ast.Exists); ok {
			out[x.Binder] = true
		}
	}
	return out
}
