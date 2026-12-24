//ff:func feature=oatg type=util control=iteration dimension=2
//ff:what endpoints — 흐름 문서의 업무 가운데 operationId 이름인 것을 op·문서 폴더·이름 위치로 펼친다(파싱 실패·자원 문서는 건너뛴다)
package oatg

import (
	"path"

	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// endpoints flattens, in document order, every tangdown:업무 endpoint of a
// flow document of set that is named after an operationId of byID, with
// its operation, the folder of its document and the position of its name
// (the endpoint statement when the name is not recorded).
func endpoints(set *tangdown.Set, byID map[string]*operation) []endpoint {
	var out []endpoint
	for _, d := range set.Docs {
		if d == nil || d.AST == nil || d.Kind != tangdown.KindFlow {
			continue
		}
		for _, ep := range d.AST.Provides {
			if op := byID[ep.Name]; op != nil {
				out = append(out, endpoint{Op: op, Dir: path.Dir(d.Path), Pos: spanPos(d.Path, ep.NameSpan, ast.Exec{Line: ep.Line, Col: ep.Col})})
			}
		}
	}
	return out
}
