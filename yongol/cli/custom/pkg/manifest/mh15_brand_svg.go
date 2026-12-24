//ff:func feature=manifest type=rule control=sequence
//ff:what mh15BrandSVG — 로고가 SVG인데 images 폴더에 세트 파일이 다 있지 않다(SVG는 래스터화하지 않는다)
package manifest

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh15BrandSVG finds an SVG logo while the images folder lacks some file
// of the image set: the generator copies an SVG (also as favicon.svg) but
// does not rasterize it, so it cannot derive the missing images.
func mh15BrandSVG(in *input) []Finding {
	b := readBrand(in)
	if b == nil || b.Logo == nil {
		return nil
	}
	missing := brandMissing(b)
	if !manifestCase(policy.CheckingMFV065, map[string]any{"missing": missing, "svg": logoSVG(in.m.Metadata.Logo)}) {
		return nil
	}
	return []Finding{{Path: "metadata.logo", Message: "metadata.logo " + quote(in.m.Metadata.Logo) + " is SVG, which the generator does not rasterize; put " + strings.Join(missing, ", ") + " in the metadata.images folder, or use a PNG or WebP logo"}}
}
