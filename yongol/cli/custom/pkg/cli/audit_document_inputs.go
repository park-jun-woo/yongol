//ff:func feature=cli type=util control=iteration dimension=2
//ff:what auditDocumentInputs — 문서 하나의 업무마다 yongol/model do가 사용자 입력을 그대로 저장하는 열들(맥락을 덮어쓸 수 있는 run·시스템 실행 뒤의 do는 뺀다)
package cli

import "github.com/tangine/tangcore/go/pkg/ast"

// auditDocumentInputs returns the columns the endpoints of doc store user
// input in. Internal trigger bodies have no request and are not read. A run
// or a system may write any context root, so no do after one is proven to
// store the input as given; those before it are.
func auditDocumentInputs(doc *ast.Document, queries map[string]auditQuery) []auditInput {
	models := auditModelAliases(doc)
	var out []auditInput
	for _, end := range doc.Provides {
		roots := auditRoots(end)
		for _, e := range end.Execs {
			if e.Kind == ast.RunExec || e.System != "" {
				break
			}
			if e.Kind != ast.DoExec || e.Func == nil || !models[e.Func.Alias] {
				continue
			}
			if q, ok := queries[e.Func.Name]; ok {
				out = append(out, auditStored(q, auditParams(e, q.Query, roots))...)
			}
		}
	}
	return out
}
