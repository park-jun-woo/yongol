//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=selection
//ff:what exprOperands — 조건식 노드 하나가 직접 가진 피연산자(좌변·우변·한정사 원천)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// exprOperands returns the operands e holds itself (not those of its
// sub-expressions): a comparison's sides, an exists source. A single-step
// left side written as Field becomes a one-step Path.
func exprOperands(e ast.Expr) []ast.Operand {
	switch v := e.(type) {
	case ast.Compare:
		var out []ast.Operand
		if v.Lhs != nil {
			out = append(out, v.Lhs)
		} else if v.Field != "" {
			out = append(out, ast.Path{Steps: []string{v.Field}})
		}
		if v.Rhs != nil {
			out = append(out, v.Rhs)
		}
		return out
	case ast.Exists:
		return []ast.Operand{v.Source}
	default:
		return nil
	}
}
