//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what claimKeys — 클레임 키(JWT 키) 집합
package tgmf

import "github.com/park-jun-woo/yongol/pkg/manifest"

// claimKeys returns the JWT claim keys of claims, as written.
func claimKeys(claims map[string]manifest.Claim) map[string]bool {
	out := map[string]bool{}
	for _, c := range claims {
		out[c.Key] = true
	}
	return out
}
