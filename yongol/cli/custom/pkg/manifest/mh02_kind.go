//ff:func feature=manifest type=rule control=sequence
//ff:what mh02Kind — kind가 Project가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh02Kind finds a kind other than Project.
func mh02Kind(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV002, map[string]any{"kind": in.m.Kind}) {
		return nil
	}
	return []Finding{{Path: "kind", Message: "kind " + quote(in.m.Kind) + " is not \"Project\""}}
}
