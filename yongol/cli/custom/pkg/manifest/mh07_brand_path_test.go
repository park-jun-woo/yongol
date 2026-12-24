//ff:func feature=manifest type=test control=sequence
//ff:what mh07BrandPath — specs 안의 깨끗한 상대 경로는 통과, URL·절대·역슬래시·밖으로 나감·깨끗하지 않음은 그 키에서 걸린다
package manifest

import "testing"

func TestMh07BrandPath(t *testing.T) {
	expectFindings(t, mh07BrandPath(testInput(t, "kind: Project\n")))
	ok := "metadata:\n  logo: assets/logo.svg\n  images: assets/brand/images\n"
	expectFindings(t, mh07BrandPath(testInput(t, ok)))
	urls := "metadata:\n  logo: https://cdn.example.com/l.svg\n  images: \"data:image/png;base64,AAAA\"\n"
	expectFindings(t, mh07BrandPath(testInput(t, urls)), "metadata.logo", "metadata.images")
	abs := "metadata:\n  logo: /srv/logo.svg\n  images: assets\\images\n"
	expectFindings(t, mh07BrandPath(testInput(t, abs)), "metadata.logo", "metadata.images")
	out := "metadata:\n  logo: ../brand/logo.svg\n  images: ./images\n"
	expectFindings(t, mh07BrandPath(testInput(t, out)), "metadata.logo", "metadata.images")
}
