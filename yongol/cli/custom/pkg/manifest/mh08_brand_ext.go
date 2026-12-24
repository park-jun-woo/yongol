//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mh08BrandExt — 로고의 확장자가 받는 이미지 형식(.svg, .png, .webp)이 아니다
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh08BrandExt finds a logo whose extension (case ignored) is not one it
// accepts. The images folder has no extension to check, and paths
// MFV-054 already rejects are skipped.
func mh08BrandExt(in *input) []Finding {
	var out []Finding
	for _, a := range brandAssets(in.m.Metadata) {
		if !manifestCase(policy.CheckingMFV055, brandObservations(a)) {
			continue
		}
		out = append(out, Finding{Path: a.Key, Message: a.Key + " " + quote(a.Path) + " must be one of " + strings.Join(a.Exts, ", ")})
	}
	return out
}
