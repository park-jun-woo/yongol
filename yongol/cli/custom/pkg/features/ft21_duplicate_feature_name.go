//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-001 — 두 feature가 같은 이름을 쓰면 lint(GUI에서 헷갈린다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft21DuplicateFeatureName finds two features with one name. Their ids
// still tell them apart in the lock, so this is advice only.
func ft21DuplicateFeatureName(doc *Document) []finding {
	var out []finding
	seen := map[string]string{} // name → first feature id
	declared := keyPresent(seen)
	for i, f := range doc.Features {
		if featureVerdict(policy.CheckingFTL001, map[string]any{"name": f.Name, "seen": declared(f.Name)}) {
			first := seen[f.Name]
			out = append(out, finding{Path: fmt.Sprintf("features[%d].name", i), Message: fmt.Sprintf("feature name %q is also used by feature %q", f.Name, first), Advice: "Give each feature a name people can tell apart"})
			continue
		}
		seen[f.Name] = f.ID
	}
	return out
}
