//ff:func feature=manifest type=util control=sequence
//ff:what brandAssets — metadata의 브랜드 경로 둘(로고, 이미지 폴더)과 로고가 받는 확장자(폴더는 없음)
package manifest

// brandAssets lists the brand paths of md: the logo with the extensions
// it accepts (logoExts) and the images folder, which has none.
func brandAssets(md Metadata) []brandAsset {
	return []brandAsset{
		{Key: "metadata.logo", Path: md.Logo, Exts: logoExts},
		{Key: "metadata.images", Path: md.Images},
	}
}
