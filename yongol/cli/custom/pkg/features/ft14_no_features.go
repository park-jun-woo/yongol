//ff:func feature=features type=rule control=sequence
//ff:what FTV-013 — features 목록이 없거나 비면 check
package features

import policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"

// ft14NoFeatures finds a file without features. A present features.yaml is
// the catalog; an empty one would let every OpenAPI operation go
// undeclared.
func ft14NoFeatures(doc *Document) []finding {
	if !featureVerdict(policy.CheckingFTV013, map[string]any{"features": doc.Features}) {
		return nil
	}
	return []finding{{Path: "features", Message: "features.yaml lists no features", Advice: "List the features under features:, each with its ops"}}
}
