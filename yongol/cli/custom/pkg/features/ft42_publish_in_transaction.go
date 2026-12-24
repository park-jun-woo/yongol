//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-030 — publish가 있는 op의 data에 C·U·D가 있는데 transaction: false가 아니다(트랜잭션 안 발행은 memory 큐에서 늘 실패)
package features

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft42PublishInTransaction finds an op that publishes and, by its data
// letters, writes while it keeps the automatic transaction. The generated
// backend always runs the in-memory queue, and a publish inside a
// transaction fails there with queue.ErrTxUnsupported, so every such
// request fails. transaction: false is the way out.
func ft42PublishInTransaction(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		var data strings.Builder
		for _, crud := range r.Op.Data {
			data.WriteString(string(crud))
		}
		if featureVerdict(policy.CheckingFTV030, map[string]any{
			"transaction": transactionValue(r.Op.Transaction),
			"crud":        data.String(),
			"publish":     r.Op.Publish,
		}) {
			out = append(out, finding{Path: r.Path + ".publish", Message: fmt.Sprintf("op %q publishes and writes (C, U or D in data) inside the automatic transaction; the generated in-memory queue rejects a publish inside a transaction", r.Op.OperationID), Advice: "Write transaction: false on the op (each write then commits at once and the publish runs after), or move the publish to an op that does not write"})
		}
	}
	return out
}
