//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what mh14BrandSize — images 폴더의 세트 파일이 이름이 정한 크기가 아니다(png는 그 크기 하나, favicon.ico는 16·32·48을 모두 담는다)
package manifest

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh14BrandSize finds files of the image set whose pixel size is not the
// one their name stands for (brandSizeProblem). Files MFV-062 reports
// are skipped.
func mh14BrandSize(in *input) []Finding {
	b := readBrand(in)
	if b == nil {
		return nil
	}
	var out []Finding
	for _, img := range BrandImages() {
		f, ok := b.Images[img.Name]
		if !ok || f.Problem != "" {
			continue
		}
		missing := 0
		for _, size := range img.Sizes {
			if !slices.Contains(f.Sizes, size) {
				missing++
			}
		}
		pngFrames := 0
		if len(img.Sizes) == 1 {
			pngFrames = len(f.Sizes)
		}
		if !manifestCase(policy.CheckingMFV064, map[string]any{"missing": missing, "pngFrames": pngFrames}) {
			why := brandSizeProblem(img, f.Sizes)
			out = append(out, Finding{Path: "metadata.images", Message: "metadata.images " + quote(in.m.Metadata.Images) + ": " + img.Name + " " + why})
		}
	}
	return out
}
