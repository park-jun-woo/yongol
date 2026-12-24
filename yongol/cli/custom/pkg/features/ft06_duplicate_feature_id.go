//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-005 — feature id가 두 번 나오면 check(승인 잠금의 열쇠)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft06DuplicateFeatureID finds a feature id used twice. The id keys the
// approval lock, so two features with one id could not be approved apart. In a folder the
// first may be in another file, named in the message.
func ft06DuplicateFeatureID(doc *Document) []finding {
	var out []finding
	seen := map[string]int{} // id → index of the first feature
	declared := keyPresent(seen)
	for i, f := range doc.Features {
		if featureVerdict(policy.CheckingFTV005, map[string]any{"id": f.ID, "seen": declared(f.ID)}) {
			first := seen[f.ID]
			out = append(out, finding{Path: fmt.Sprintf("features[%d].id", i), Message: fmt.Sprintf("feature id %q is used twice (first at %s)", f.ID, posRef(doc.Source.At(fmt.Sprintf("features[%d].id", first)), doc.Source.At(fmt.Sprintf("features[%d].id", i)))), Advice: "Give each feature its own id"})
			continue
		}
		seen[f.ID] = i
	}
	return out
}
