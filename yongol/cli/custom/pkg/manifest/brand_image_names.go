//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what brandImageNames — 브랜드 이미지 세트의 파일 이름들(BrandImages 순서)
package manifest

// brandImageNames lists the names of BrandImages in their order.
func brandImageNames() []string {
	var out []string
	for _, img := range BrandImages() {
		out = append(out, img.Name)
	}
	return out
}
