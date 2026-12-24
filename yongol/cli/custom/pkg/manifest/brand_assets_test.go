//ff:func feature=manifest type=test control=sequence
//ff:what brandAssets — 로고(확장자 셋)·images 폴더(확장자 없음) 두 키를 적힌 경로와 함께 이 순서로 낸다
package manifest

import (
	"reflect"
	"testing"
)

func TestBrandAssets(t *testing.T) {
	got := brandAssets(Metadata{Name: "shop", Logo: "a/l.svg", Images: "a/images"})
	want := []brandAsset{
		{Key: "metadata.logo", Path: "a/l.svg", Exts: []string{".svg", ".png", ".webp"}},
		{Key: "metadata.images", Path: "a/images"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("brandAssets = %+v, want %+v", got, want)
	}
}
