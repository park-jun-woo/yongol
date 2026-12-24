//ff:func feature=manifest type=rule control=sequence
//ff:what mh01APIVersion — apiVersion이 yongol/v1이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh01APIVersion finds an apiVersion other than yongol/v1.
func mh01APIVersion(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV001, map[string]any{"version": in.m.APIVersion}) {
		return nil
	}
	return []Finding{{Path: "apiVersion", Message: "apiVersion " + quote(in.m.APIVersion) + " is not \"yongol/v1\""}}
}
