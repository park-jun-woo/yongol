//ff:func feature=manifest type=util control=sequence
//ff:what readBrand — 브랜드 이미지 규칙이 읽는 파일을 specs 폴더에서 한 번만 읽는다(폴더가 없으면 nil, 경로가 틀린 키는 읽지 않는다)
package manifest

import (
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// readBrand reads the brand files from the specs folder in.dir once and
// keeps them on in, so every brand image rule sees the same read. It
// returns nil when there is no folder (Options.Dir unset). A logo or
// images path that MFV-054 or MFV-055 rejects is not read.
func readBrand(in *input) *brandFiles {
	if in.brand != nil || in.dir == "" {
		return in.brand
	}
	md := in.m.Metadata
	b := &brandFiles{Images: map[string]brandFile{}}
	if logoReadable(md.Logo) {
		f := readLogo(filepath.Join(in.dir, filepath.FromSlash(md.Logo)))
		b.Logo = &f
	}
	if manifestCase(policy.CheckingBrandReadable, brandObservations(brandAsset{Key: "metadata.images", Path: md.Images})) {
		readImagesDir(b, filepath.Join(in.dir, filepath.FromSlash(md.Images)))
	}
	in.brand = b
	return b
}
