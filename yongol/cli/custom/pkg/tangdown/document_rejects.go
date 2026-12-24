//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.rejects — 사안에서 노드마다 붙은 거절 함수(yongol/reject do) 이름
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// rejects maps each node of c to the yongol/reject functions its do edges
// run, in order.
func (d *Document) rejects(c ast.Case) map[string][]string {
	out := map[string][]string{}
	for _, e := range c.Execs {
		if e.Kind != ast.DoExec || e.Func == nil {
			continue
		}
		if p, _ := d.seePath(e.Func.Alias); p == pathReject {
			out[e.Node] = append(out[e.Node], e.Func.Name)
		}
	}
	return out
}
