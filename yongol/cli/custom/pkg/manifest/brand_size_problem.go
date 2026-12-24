//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what brandSizeProblem — 읽은 크기들이 세트 파일의 크기와 맞지 않는 까닭(PNG는 정확히 그 크기, ICO는 모든 크기를 포함. 맞으면 "")
package manifest

import (
	"image"
	"slices"
)

// brandSizeProblem says why got, the sizes a file of the image set holds,
// do not fit img, or "" when they do: a PNG holds exactly its one size,
// favicon.ico holds every size of img (other entries are allowed).
func brandSizeProblem(img BrandImage, got []image.Point) string {
	if len(img.Sizes) == 1 && (len(got) != 1 || got[0] != img.Sizes[0]) {
		return "is " + sizesText(got) + ", want " + sizesText(img.Sizes)
	}
	var missing []image.Point
	for _, s := range img.Sizes {
		if !slices.Contains(got, s) {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		return "holds " + sizesText(got) + " but not " + sizesText(missing)
	}
	return ""
}
