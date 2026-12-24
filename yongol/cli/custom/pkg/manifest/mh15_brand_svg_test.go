//ff:func feature=manifest type=test control=sequence
//ff:what mh15BrandSVG — SVG 로고인데 images에 세트가 다 없으면 metadata.logo에서 걸리고, 다 있거나 래스터 로고면 통과
package manifest

import "testing"

func TestMh15BrandSVG(t *testing.T) {
	dir := brandFixture(t)
	expectFindings(t, mh15BrandSVG(dirInput(t, "metadata:\n  logo: brand/logo.svg\n", dir)), "metadata.logo")
	expectFindings(t, mh15BrandSVG(dirInput(t, "metadata:\n  logo: brand/logo.svg\n  images: brand/wrong\n", dir)), "metadata.logo")
	expectFindings(t, mh15BrandSVG(dirInput(t, "metadata:\n  logo: brand/logo.svg\n  images: brand/images\n", dir)))
	expectFindings(t, mh15BrandSVG(dirInput(t, "metadata:\n  logo: brand/logo.png\n", dir)))
	expectFindings(t, mh15BrandSVG(dirInput(t, "metadata:\n  logo: brand/none.svg\n", dir)), "metadata.logo")
}
