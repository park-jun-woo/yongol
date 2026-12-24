//ff:func feature=tangdown type=rule control=selection
//ff:what Document.entryDiags — features가 정한 종류대로 문서를 검사한다(handle이면 처리기 검사, op면 op 검사)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// entryDiags checks d as the catalog entry e it was matched to: a handler
// document for a topic handle, an operation document for an op.
func (d *Document) entryDiags(e catalogEntry) []diagnostic.Diagnostic {
	switch {
	case e.Topic != nil:
		return d.handlerDiags(*e.Topic)
	default:
		return d.opDiags(*e.Op)
	}
}
