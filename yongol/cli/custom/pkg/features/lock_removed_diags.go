//ff:func feature=features type=rule control=iteration dimension=1
//ff:what lockRemovedDiags — 잠금에 있는데 지금 없는 feature마다 FTV-022(id 순)
package features

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// lockRemovedDiags reports, in id order, every approved feature that doc no
// longer has; removing a feature needs approval too. They are placed at the
// features key. cur is Hash(doc).
func lockRemovedDiags(doc *Document, cur Lock, lock *Lock) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, id := range sortedKeys(lock.Features) {
		_, ok := cur.Features[id]
		if featureVerdict(policy.CheckingFTV022, map[string]any{"present": ok}) {
			diags = append(diags, lockDiag(doc, "features", CodeLockRemoved, fmt.Sprintf("approved feature %q was removed", id)))
		}
	}
	return diags
}
