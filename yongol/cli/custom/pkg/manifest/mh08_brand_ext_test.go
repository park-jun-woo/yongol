//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what mh08BrandExt — 로고의 확장자(svg·png·webp, 대소문자 무시)는 통과, 맞지 않거나 없으면 걸리고, 경로가 틀린 것과 images 폴더는 건너뛴다
package manifest

import "testing"

func TestMh08BrandExt(t *testing.T) {
	expectFindings(t, mh08BrandExt(testInput(t, "kind: Project\n")))
	expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: assets/logo.WEBP\n  images: assets/images\n")))
	expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: assets/logo.svg\n")))
	expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: assets/logo.gif\n")), "metadata.logo")
	expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: assets/logo\n")), "metadata.logo")
	expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: https://x.example/l.jpg\n")))
	for _, path := range []string{"../outside.bmp", "./dirty.jpg", "/absolute.jpg", "assets\\image.gif", "C:relative.bmp"} {
		expectFindings(t, mh08BrandExt(testInput(t, "metadata:\n  logo: '"+path+"'\n")))
		if logoReadable(path) {
			t.Errorf("read rejected path %q", path)
		}
	}
	if !logoReadable("assets/logo.WEBP") || logoReadable("assets/logo.gif") || logoReadable("../logo.png") || logoReadable("") {
		t.Error("read gate disagrees with path or extension policy")
	}
}
