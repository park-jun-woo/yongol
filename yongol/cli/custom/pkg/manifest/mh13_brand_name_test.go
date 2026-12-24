//ff:func feature=manifest type=test control=sequence
//ff:what mh13BrandName — images 폴더의 세트 밖 파일·하위 폴더는 항목마다 metadata.images에서 걸리고, 세트 이름만 있으면 통과
package manifest

import "testing"

func TestMh13BrandName(t *testing.T) {
	dir := brandFixture(t)
	expectFindings(t, mh13BrandName(dirInput(t, "metadata:\n  images: brand/images\n", dir)))
	expectFindings(t, mh13BrandName(dirInput(t, "metadata:\n  images: brand/wrong\n", dir)))
	expectFindings(t, mh13BrandName(dirInput(t, "metadata:\n  images: brand/typo\n", dir)), "metadata.images", "metadata.images")
}
