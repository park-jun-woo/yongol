//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-022 — 거절(yongol/reject)이 반박 규칙 아닌 노드에 붙었다
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tg24RejectNode finds reject do edges on nodes that are not counter
// rules: a rejection fires when a counter (the reason to refuse) holds
// (GRAMMAR.md).
func tg24RejectNode(d *Document) []finding {
	var out []finding
	for _, c := range d.AST.Cases {
		for _, e := range c.Execs {
			if e.Kind != ast.DoExec || e.Func == nil {
				continue
			}
			p, _ := d.seePath(e.Func.Alias)
			if n, ok := caseNode(&c, e.Node); p == pathReject && (!ok || n.Role != ast.CounterRule) {
				out = append(out, finding{Line: e.Line, Message: fmt.Sprintf("reject %s is attached to %q, which is not a counter rule", e.Func.Name, e.Node), Advice: "Attach rejections to the counter rule that states the reason"})
			}
		}
	}
	return out
}
