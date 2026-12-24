//ff:func feature=features type=rule control=iteration dimension=1
//ff:what lockFeatureDiags — feature마다 잠금에 없으면 FTV-021, 해시가 다르면 FTV-020
package features

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// lockFeatureDiags reports, in source order, every feature of doc that the
// lock does not hold (never approved) or holds with another hash (changed
// since approval). cur is Hash(doc).
func lockFeatureDiags(doc *Document, cur Lock, lock *Lock) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for i, f := range doc.Features {
		path := fmt.Sprintf("features[%d]", i)
		old, ok := lock.Features[f.ID]
		if featureVerdict(policy.CheckingFTV021, map[string]any{"recorded": ok}) {
			diags = append(diags, lockDiag(doc, path, CodeLockUnapproved, fmt.Sprintf("feature %q is not approved", f.ID)))
			continue
		}
		if featureVerdict(policy.CheckingFTV020, map[string]any{"recorded": ok, "current": cur.Features[f.ID], "approved": old}) {
			diags = append(diags, lockDiag(doc, path, CodeLockChanged, fmt.Sprintf("feature %q changed since it was approved", f.ID)))
		}
	}
	return diags
}
