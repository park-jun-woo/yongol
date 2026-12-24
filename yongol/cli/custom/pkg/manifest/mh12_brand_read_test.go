//ff:func feature=manifest type=test control=sequence
//ff:what mh12BrandRead — 없는 로고·없는 폴더·형식이 틀린 세트 파일은 그 키에서 걸리고, 폴더가 없거나(Dir 미설정) 경로가 틀린 키는 읽지 않는다
package manifest

import "testing"

func TestMh12BrandRead(t *testing.T) {
	dir := brandFixture(t)
	writeTestFile(t, dir+"/brand/bad.webp", []byte("not webp"))
	expectFindings(t, mh12BrandRead(testInput(t, "metadata:\n  logo: brand/none.png\n")))
	expectFindings(t, mh12BrandRead(dirInput(t, "metadata:\n  logo: brand/logo.png\n  images: brand/images\n", dir)))
	expectFindings(t, mh12BrandRead(dirInput(t, "metadata:\n  logo: brand/logo.svg\n", dir)))
	expectFindings(t, mh12BrandRead(dirInput(t, "metadata:\n  logo: brand/none.png\n  images: brand/none\n", dir)), "metadata.logo", "metadata.images")
	expectFindings(t, mh12BrandRead(dirInput(t, "metadata:\n  logo: brand/bad.webp\n  images: brand/wrong\n", dir)), "metadata.logo", "metadata.images")
	expectFindings(t, mh12BrandRead(dirInput(t, "metadata:\n  logo: ../logo.png\n  images: /abs\n", dir)))
}
