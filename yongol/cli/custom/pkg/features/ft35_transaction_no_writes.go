//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTL-010 — transaction: false인 op·구독 처리기의 data에 C·U·D가 하나도 없으면 lint(쓰기가 없으면 트랜잭션도 열리지 않는다)
package features

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft35TransactionNoWrites finds an op or topic handler with transaction: false whose data
// declares no C, U or D. Without a write no transaction is opened, so the
// exception changes nothing. The catalog alone knows writes only from the
// data letters; the Model calls are a cross check.
func ft35TransactionNoWrites(doc *Document) []finding {
	var out []finding
	for _, r := range dataRefs(doc) {
		var data strings.Builder
		for _, crud := range r.Data {
			data.WriteString(string(crud))
		}
		if featureVerdict(policy.CheckingFTL010, map[string]any{
			"transaction": transactionValue(r.Transaction),
			"crud":        data.String(),
		}) {
			out = append(out, finding{Path: r.Path + ".transaction", Message: fmt.Sprintf("%s %q writes transaction: false but its data has no C, U or D", r.What, r.Name), Advice: "Remove transaction: an op or handler that does not write opens no transaction"})
		}
	}
	return out
}
