//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what brandMissing — images 폴더에 없어 로고에서 파생할 세트 파일 이름들(BrandImages 순서)
package manifest

// brandMissing lists the names of BrandImages that the images folder of b
// does not hold, in their order: the generator derives these from the
// logo.
func brandMissing(b *brandFiles) []string {
	var out []string
	for _, name := range brandImageNames() {
		if _, ok := b.Images[name]; !ok {
			out = append(out, name)
		}
	}
	return out
}
