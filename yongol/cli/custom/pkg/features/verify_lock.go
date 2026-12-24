//ff:func feature=features type=rule control=sequence
//ff:what VerifyLock — 승인 잠금과 지금 모델을 견줘 바뀐·승인 안 된·지워진 feature와 테이블 변경을 진단한다
package features

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// VerifyLock compares doc with the approval lock. It reports each feature
// that changed since it was approved (FTV-020) or was never approved
// (FTV-021) at the feature, each approved feature that is gone (FTV-022),
// and, only when no feature is reported, a change of the whole-file hash
// (FTV-023): then what changed is a table no feature uses. A nil lock
// means nothing is approved yet. doc must come from Parse and pass Check.
func VerifyLock(doc *Document, lock *Lock) []diagnostic.Diagnostic {
	if lock == nil {
		lock = &Lock{}
	}
	cur := Hash(doc)
	diags := lockFeatureDiags(doc, cur, lock)
	diags = append(diags, lockRemovedDiags(doc, cur, lock)...)
	if featureVerdict(policy.CheckingFTV023, map[string]any{
		"otherChanges": diags,
		"current":      cur.Hashes[FileName],
		"approved":     lock.Hashes[FileName],
	}) {
		diags = append(diags, lockDiag(doc, "tables", CodeLockTables, "tables changed since approval (a table no feature uses)"))
	}
	diagnostic.Sort(diags)
	return diags
}
