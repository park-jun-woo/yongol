//ff:func feature=manifest type=util control=sequence
//ff:what BrandImages — 브랜드 이미지 세트(파비콘 ico 16·32·48, apple-touch-icon 180, 매니페스트 192·512·maskable 512, og 1200×630) 고정 순서
package manifest

import "image"

// BrandImages is the brand image set, in this fixed order: the browser
// tab icon (favicon.ico with 16, 32 and 48), the iOS home screen icon
// (apple-touch-icon.png, 180), the web app manifest icons (icon-192.png,
// icon-512.png, and icon-maskable-512.png for purpose maskable) and the
// link preview image (og-image.png, 1200×630, og:image and twitter
// summary_large_image). These are the only names metadata.images may
// hold (MFV-063); the generator copies each one the folder holds and
// derives the rest from metadata.logo.
func BrandImages() []BrandImage {
	sq := func(n int) []image.Point { return []image.Point{{n, n}} }
	return []BrandImage{
		{Name: "favicon.ico", Sizes: []image.Point{{16, 16}, {32, 32}, {48, 48}}},
		{Name: "apple-touch-icon.png", Sizes: sq(180)},
		{Name: "icon-192.png", Sizes: sq(192)},
		{Name: "icon-512.png", Sizes: sq(512)},
		{Name: "icon-maskable-512.png", Sizes: sq(512)},
		{Name: "og-image.png", Sizes: []image.Point{{1200, 630}}},
	}
}
