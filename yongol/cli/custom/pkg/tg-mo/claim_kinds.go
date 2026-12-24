//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what claimKinds — manifest 클레임마다 current-claim 키(kebab)와 값 꼴
package tgmo

import "github.com/park-jun-woo/yongol/pkg/manifest"

// claimKinds maps the 맥락["current-claim"] key of every manifest claim
// (its JWT key in kebab-case, as the generated middleware writes it) to
// its value kind.
func claimKinds(claims map[string]manifest.Claim) map[string]valueKind {
	out := map[string]valueKind{}
	for _, c := range claims {
		out[kebabName(c.Key)] = claimKind(c.Type)
	}
	return out
}
