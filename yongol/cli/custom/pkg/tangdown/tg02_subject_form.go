//ff:func feature=tangdown type=rule control=selection
//ff:what YGV-002 — 주제 꼴: 자원 문서는 테이블 키(snake_case), 흐름 문서는 PascalCase 이름
package tangdown

import "fmt"

// tg02SubjectForm finds a subject of the wrong form: a resource document
// is named by its table key, a flow document by an operationId or
// subscriber name (exported Go identifier).
func tg02SubjectForm(d *Document) []finding {
	s := d.AST.Subject
	switch {
	case d.Kind == KindResource && !isTableKey(s):
		return []finding{{At: d.AST.SubjectNameSpan, Message: fmt.Sprintf("resource subject %q is not a table key (lower snake_case)", s), Advice: "Use the features tables key, e.g. `workflows`"}}
	case d.Kind == KindFlow && !isExportedIdent(s):
		return []finding{{At: d.AST.SubjectNameSpan, Message: fmt.Sprintf("flow subject %q is not a PascalCase operation name", s), Advice: "Use the operationId, e.g. `ExecuteWorkflow`"}}
	default:
		return nil
	}
}
