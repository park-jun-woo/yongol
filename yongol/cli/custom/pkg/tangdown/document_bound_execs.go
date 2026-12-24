//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.boundExecs — 바인딩이 필요한 do/undo 간선(거절 빼고) 목록과 함수 키
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// boundExecs returns every do/undo edge of d except rejections (which
// take no arguments), in case order.
func (d *Document) boundExecs() []boundExec {
	var out []boundExec
	for _, c := range d.AST.Cases {
		for _, e := range c.Execs {
			if e.Func == nil {
				continue
			}
			if p, _ := d.seePath(e.Func.Alias); p != pathReject && e.Kind != ast.RunExec {
				out = append(out, boundExec{Key: e.Func.Alias + "." + e.Func.Name, Line: e.Line})
			}
		}
	}
	return out
}
