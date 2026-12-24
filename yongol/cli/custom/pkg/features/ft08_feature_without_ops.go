//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-007 — ops도 topics도 없는 feature는 check(기계가 대조할 것이 없는 승인)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft08FeatureWithoutOps finds a feature with no ops and no topics (a
// feature that only subscribes has handlers to hold the code to). Ops are what the
// other SSOTs are checked against; a feature without them would be
// approved without anything to hold the code to.
func ft08FeatureWithoutOps(doc *Document) []finding {
	var out []finding
	for i, f := range doc.Features {
		if featureVerdict(policy.CheckingFTV007, map[string]any{"ops": f.Ops, "topics": f.Topics}) {
			out = append(out, finding{Path: fmt.Sprintf("features[%d]", i), Message: fmt.Sprintf("feature %q has no ops and no topics", f.ID), Advice: "List the operations (or the topics it subscribes to) that make up the feature, or drop the feature"})
		}
	}
	return out
}
