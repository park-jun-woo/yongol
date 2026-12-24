//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Document.opDiags — op 문서: message 루트를 읽으면 YGV-036, 발행이 op의 publish 명세와 다르면 YGV-039
package tangdown

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// opDiags checks d, the operation document of op: it answers a request
// and has no message; what it publishes is op's publish list.
func (d *Document) opDiags(op features.Op) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, r := range d.references() {
		if judge(policy.CheckingYGV036, map[string]any{"handler": false, "root": r.Steps[0]}) {
			out = append(out, d.crossDiag(CodeHandlerRoot, posSpan(r.Pos), fmt.Sprintf("op %q reads message (in %s of %q); only a topic handler has a message", op.OperationID, r.Site, r.Owner), "Read request, query, client or current-claim in an operation"))
		}
	}
	return append(out, d.publishDiags(op)...)
}
