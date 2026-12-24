//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what claimKebabs — 클레임 키들의 kebab 꼴 집합(맥락["current-claim"]의 키)
package tgmf

import "github.com/park-jun-woo/yongol/pkg/manifest"

// claimKebabs returns the current-claim keys of claims: the kebab-case
// name of each claim key, as the generated server writes them.
func claimKebabs(claims map[string]manifest.Claim) map[string]bool {
	out := map[string]bool{}
	for _, c := range claims {
		out[kebabName(c.Key)] = true
	}
	return out
}
