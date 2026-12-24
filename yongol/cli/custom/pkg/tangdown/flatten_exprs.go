//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what flattenExprs — 조건식 목록 각각을 flattenExpr로 펴서 잇는다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// flattenExprs flattens every expression of terms in order.
func flattenExprs(terms []ast.Expr) []ast.Expr {
	var out []ast.Expr
	for _, t := range terms {
		out = append(out, flattenExpr(t)...)
	}
	return out
}
