//ff:func feature=generate type=generator control=selection
//ff:what deriveBrandImage — 브랜드 이미지 하나를 로고에서 파생한다(ico·투명 정사각 아이콘, 흰 배경 apple, 80% 안전 원 maskable, 흰 배경 가운데 og)
package generate

import (
	"image"
	"image/color"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// deriveBrandImage draws img from the decoded logo, keeping its aspect
// ratio and centring it:
//   - favicon.ico: deriveICO, a transparent square per size;
//   - apple-touch-icon.png: the logo fitted on an opaque white square;
//   - icon-maskable-512.png: white square, the logo inside the safe circle
//     (80% of the side across: its diagonal fits the circle);
//   - og-image.png: white 1200×630, the logo fitted in the middle 60%;
//   - icon-192.png, icon-512.png: the logo fitted on a transparent square.
func deriveBrandImage(img manifest.BrandImage, logo image.Image) ([]byte, error) {
	size, b := img.Sizes[0], logo.Bounds()
	switch img.Name {
	case "favicon.ico":
		return deriveICO(img.Sizes, logo)
	case "apple-touch-icon.png":
		return encodePNG(placeLogo(size, color.White, logo, fitScale(b, size)))
	case "icon-maskable-512.png":
		return encodePNG(placeLogo(size, color.White, logo, safeScale(b, 0.8*float64(min(size.X, size.Y)))))
	case "og-image.png":
		return encodePNG(placeLogo(size, color.White, logo, fitScale(b, image.Pt(size.X*6/10, size.Y*6/10))))
	}
	return encodePNG(placeLogo(size, nil, logo, fitScale(b, size)))
}
