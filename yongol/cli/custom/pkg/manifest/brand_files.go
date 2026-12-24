//ff:type feature=manifest type=model
//ff:what brandFiles — specs 폴더에서 한 번 읽은 브랜드 이미지(로고, images 폴더의 세트 파일, 전체 항목 이름, 폴더를 못 읽은 까닭)
package manifest

// brandFiles is what readBrand read from the specs folder: the logo (nil
// when metadata.logo is unset or MFV-054/055 reject it), the files of the
// metadata.images folder that carry a name of BrandImages, all
// entries of that folder in name order (a sub-folder ends in /), and why
// the folder cannot be listed. Without metadata.images, or with a path
// MFV-054 rejects, the folder holds nothing: every image is derived.
type brandFiles struct {
	Logo       *brandFile
	Images     map[string]brandFile
	Entries    []string
	DirProblem string
}
