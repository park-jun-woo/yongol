//ff:func feature=manifest type=test control=sequence
//ff:what mh14BrandSize — 이름의 크기가 아닌 png, 16·32·48을 다 담지 않은 ico는 걸리고, 못 읽는 파일은 건너뛰며 바른 세트는 통과
package manifest

import (
	"image"
	"testing"
)

func TestMh14BrandSize(t *testing.T) {
	dir := brandFixture(t)
	expectFindings(t, mh14BrandSize(dirInput(t, "metadata:\n  images: brand/images\n", dir)))
	expectFindings(t, mh14BrandSize(dirInput(t, "metadata:\n  images: brand/wrong\n", dir)), "metadata.images", "metadata.images")
	ico := BrandImages()[0]
	if why := brandSizeProblem(ico, []image.Point{{16, 16}, {32, 32}, {48, 48}, {64, 64}}); why != "" {
		t.Errorf("ico with an extra size: %q", why)
	}
	if why := brandSizeProblem(BrandImages()[5], []image.Point{{1200, 630}, {1, 1}}); why == "" {
		t.Error("og-image with two sizes passed")
	}
}
