//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=selection pattern=recursive
//ff:what flattenExpr — 조건식 트리의 노드를 앞순서 목록으로 편다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// flattenExpr returns e and every sub-expression in pre-order; nil gives
// none. tangdown's own walker (validate.walkExpr) is not exported (tangdown
// requirement R5).
func flattenExpr(e ast.Expr) []ast.Expr {
	if e == nil {
		return nil
	}
	out := []ast.Expr{e}
	switch v := e.(type) {
	case ast.Logic:
		out = append(out, flattenExprs(v.Terms)...)
	case ast.Either:
		out = append(out, flattenExprs(v.Terms)...)
	case ast.Not:
		out = append(out, flattenExpr(v.Term)...)
	case ast.Exists:
		out = append(out, flattenExpr(v.Cond)...)
	}
	return out
}
