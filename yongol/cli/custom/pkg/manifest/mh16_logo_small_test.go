//ff:func feature=manifest type=test control=sequence
//ff:what mh16LogoSmall — 긴 변이 512보다 짧은 래스터 로고는 파생할 이미지가 있을 때만 걸린다
package manifest

import "testing"

func TestMh16LogoSmall(t *testing.T) {
	dir := brandFixture(t)
	expectFindings(t, mh16LogoSmall(dirInput(t, "metadata:\n  logo: brand/small.png\n", dir)), "metadata.logo")
	expectFindings(t, mh16LogoSmall(dirInput(t, "metadata:\n  logo: brand/small.png\n  images: brand/images\n", dir)))
	expectFindings(t, mh16LogoSmall(dirInput(t, "metadata:\n  logo: brand/logo.png\n", dir)))
	expectFindings(t, mh16LogoSmall(dirInput(t, "metadata:\n  logo: brand/logo.svg\n", dir)))
}
