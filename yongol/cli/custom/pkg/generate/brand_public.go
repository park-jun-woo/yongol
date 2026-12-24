//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what brandPublic — 로고와 브랜드 이미지 세트, 웹 앱 매니페스트를 프런트엔드 public/ 파일로 만든다(images 폴더에 있으면 복사, 없으면 로고에서 파생)
package generate

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// brandPublic makes the public/ files of a frontend app from metadata.logo
// and metadata.images, both relative to the specs folder specs:
// public/logo.<ext> (the logo as written, extension in lower case; an SVG
// also as public/favicon.svg), every image of manifest.BrandImages (copied
// from the images folder when it holds the name, else derived from the
// logo by deriveBrandImage) and public/site.webmanifest. yongl check
// passed (MFV-061..065), so the logo is there and an SVG logo comes with
// the whole set.
func brandPublic(specs string, md manifest.Metadata) (map[string][]byte, error) {
	if md.Logo == "" {
		return nil, fmt.Errorf("metadata.logo is missing (MFV-061)")
	}
	data, err := os.ReadFile(filepath.Join(specs, filepath.FromSlash(md.Logo)))
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(path.Ext(md.Logo))
	files := map[string][]byte{"public/logo" + ext: data, "public/site.webmanifest": webManifest(md)}
	if ext == ".svg" {
		files["public/favicon.svg"] = data
	}
	logo, err := decodeLogo(ext, data)
	if err != nil {
		return nil, err
	}
	for _, img := range manifest.BrandImages() {
		out, err := brandImageFile(specs, md.Images, img, logo)
		if err != nil {
			return nil, fmt.Errorf("brand image %s: %w", img.Name, err)
		}
		files["public/"+img.Name] = out
	}
	return files, nil
}
