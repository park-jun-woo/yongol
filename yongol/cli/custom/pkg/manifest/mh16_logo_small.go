//ff:func feature=manifest type=rule control=sequence
//ff:what mh16LogoSmall — 파생할 이미지가 있는데 래스터 로고의 긴 변이 512px보다 짧다
package manifest

import (
	"strconv"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh16LogoSmall finds a raster logo whose long side is below logoMinSide
// while some image is derived from it: the derived images are scaled up
// and come out blurred.
func mh16LogoSmall(in *input) []Finding {
	b := readBrand(in)
	if b == nil || b.Logo == nil || len(b.Logo.Sizes) != 1 {
		return nil
	}
	s, missing := b.Logo.Sizes[0], brandMissing(b)
	if !manifestCase(policy.CheckingMFL015, map[string]any{"longSide": max(s.X, s.Y), "missing": missing}) {
		return nil
	}
	return []Finding{{Path: "metadata.logo", Message: "metadata.logo " + quote(in.m.Metadata.Logo) + " is " + sizesText(b.Logo.Sizes) + ", below " + strconv.Itoa(logoMinSide) + " px on its long side, and " + strings.Join(missing, ", ") + " are derived from it"}}
}
