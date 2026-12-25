//ff:func feature=cli type=util control=iteration dimension=2
//ff:what auditRoots — 업무 하나에서 사용자 입력인 맥락 루트(request·query 중 업무가 스스로 쓰거나 반복 항목 이름으로 가린 것은 뺀다)
package cli

import "github.com/tangine/tangcore/go/pkg/ast"

// auditRoots returns the context roots that hold user input all through
// end: request and query, less one that a do of end writes to or that an
// iteration item shadows.
func auditRoots(end ast.Endpoint) map[string]bool {
	roots := map[string]bool{"request": true, "query": true}
	for _, e := range end.Execs {
		for _, o := range e.Outputs {
			delete(roots, o.Key)
		}
		for _, it := range e.Each {
			delete(roots, it.Item)
		}
	}
	return roots
}
