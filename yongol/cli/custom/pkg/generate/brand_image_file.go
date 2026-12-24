//ff:func feature=generate type=util control=sequence
//ff:what brandImageFile — 브랜드 이미지 하나의 내용: images 폴더에 그 이름이 있으면 그대로, 없으면 로고에서 파생(SVG 로고면 오류)
package generate

import (
	"errors"
	"image"
	"os"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// brandImageFile is the content of img: the file of that name in the
// images folder (metadata.images under specs, "" for none) as it is, or,
// when the folder does not hold it, deriveBrandImage from the decoded
// logo. With an SVG logo (logo nil) a missing image is an error; check
// reports it first (MFV-065).
func brandImageFile(specs, images string, img manifest.BrandImage, logo image.Image) ([]byte, error) {
	if images != "" {
		data, err := os.ReadFile(filepath.Join(specs, filepath.FromSlash(images), img.Name))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return data, err
		}
	}
	if logo == nil {
		return nil, errors.New("not in metadata.images and an SVG logo is not rasterized (MFV-065)")
	}
	return deriveBrandImage(img, logo)
}
