//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mh12BrandRead — 로고 파일·images 폴더·그 안의 세트 파일을 읽거나 디코딩할 수 없다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh12BrandRead finds brand files that cannot be read: a logo that is
// missing or, when raster, not a PNG or WebP; an images folder that
// cannot be listed; a file of the image set in it that is not the ICO
// (favicon.ico) or PNG its name says.
func mh12BrandRead(in *input) []Finding {
	b := readBrand(in)
	if b == nil {
		return nil
	}
	var out []Finding
	if b.Logo != nil && manifestCase(policy.CheckingMFV062, map[string]any{"problem": b.Logo.Problem}) {
		out = append(out, Finding{Path: "metadata.logo", Message: "metadata.logo " + quote(in.m.Metadata.Logo) + " " + b.Logo.Problem})
	}
	if manifestCase(policy.CheckingMFV062, map[string]any{"problem": b.DirProblem}) {
		out = append(out, Finding{Path: "metadata.images", Message: "metadata.images " + quote(in.m.Metadata.Images) + " cannot be read as a folder: " + b.DirProblem})
	}
	for _, name := range brandImageNames() {
		if f, ok := b.Images[name]; ok && manifestCase(policy.CheckingMFV062, map[string]any{"problem": f.Problem}) {
			out = append(out, Finding{Path: "metadata.images", Message: "metadata.images " + quote(in.m.Metadata.Images) + ": " + name + " " + f.Problem})
		}
	}
	return out
}
