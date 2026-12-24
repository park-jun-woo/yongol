//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-024 — op나 구독 처리기가 transaction: true를 적으면 check(트랜잭션은 쓰기가 있으면 자동이고, 적을 수 있는 값은 예외 false뿐)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft34TransactionTrue finds an op or topic handler that writes transaction: true. The
// generated backend opens a transaction by itself when the op writes, so
// true would only repeat the default; the key exists for the exception
// false.
func ft34TransactionTrue(doc *Document) []finding {
	var out []finding
	for _, r := range dataRefs(doc) {
		if featureVerdict(policy.CheckingFTV024, map[string]any{"transaction": transactionValue(r.Transaction)}) {
			out = append(out, finding{Path: r.Path + ".transaction", Message: fmt.Sprintf("%s %q writes transaction: true, which is the automatic default", r.What, r.Name), Advice: "Remove transaction (a write opens one by itself), or write transaction: false to run without one"})
		}
	}
	return out
}
