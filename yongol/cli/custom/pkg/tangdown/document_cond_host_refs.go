//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.condHostRefs — 조건식 안 host 호출(술어 rule, 값 value)을 모은다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// condHostRefs collects the host calls inside cond: a Call in predicate
// position is a rule, a Call operand is a value. Every one is placed at
// the rule's line (tangdown keeps no line inside a condition, R4).
func (d *Document) condHostRefs(cond ast.Expr, line int) []HostRef {
	var out []HostRef
	for _, e := range flattenExpr(cond) {
		if c, ok := e.(ast.Call); ok {
			out = append(out, d.hostRef(c.Fn, HostRule, line))
		}
		for _, op := range exprOperands(e) {
			if c, ok := op.(ast.Call); ok {
				out = append(out, d.hostRef(c.Fn, HostValue, line))
			}
		}
	}
	return out
}
