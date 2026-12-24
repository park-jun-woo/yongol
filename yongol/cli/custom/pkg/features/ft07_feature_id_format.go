//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-006 — feature id가 snake_case([a-z][a-z0-9_]*)가 아니면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft07FeatureIDFormat finds a feature id that is not snake_case. The id is
// a key in .yongol and may name files, so it is kept to [a-z][a-z0-9_]*.
func ft07FeatureIDFormat(doc *Document) []finding {
	var out []finding
	for i, f := range doc.Features {
		if !featureVerdict(policy.CheckingFTV006, map[string]any{"id": f.ID}) {
			continue
		}
		out = append(out, finding{Path: fmt.Sprintf("features[%d].id", i), Message: fmt.Sprintf("feature id %q must be snake_case (a lower-case letter, then lower-case letters, digits and _)", f.ID), Advice: "Write the id like post or post_image"})
	}
	return out
}
