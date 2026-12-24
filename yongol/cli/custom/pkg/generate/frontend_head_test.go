//ff:func feature=generate type=test control=sequence
//ff:what frontendHead 시험 — 제목(title, 없으면 name)·설명·링크·og 이미지, SVG 로고면 favicon.svg 링크를 더한다
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/stml/react"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestFrontendHead(t *testing.T) {
	ico := react.HeadLink{Rel: "icon", Href: "/favicon.ico", Sizes: "16x16 32x32 48x48"}
	apple := react.HeadLink{Rel: "apple-touch-icon", Href: "/apple-touch-icon.png", Sizes: "180x180"}
	want := react.Head{Title: "shop", Description: "d", Icons: []react.HeadLink{ico, apple}, Manifest: "/site.webmanifest", Image: &react.HeadImage{URL: "/og-image.png", Width: 1200, Height: 630}}
	if got := frontendHead(manifest.Metadata{Name: "shop", Description: "d", Logo: "b/logo.png"}); !reflect.DeepEqual(got, want) {
		t.Errorf("png logo: %+v", got)
	}
	want.Title = "Shop"
	want.Icons = []react.HeadLink{ico, {Rel: "icon", Href: "/favicon.svg", Type: "image/svg+xml"}, apple}
	if got := frontendHead(manifest.Metadata{Name: "shop", Title: "Shop", Description: "d", Logo: "b/logo.SVG"}); !reflect.DeepEqual(got, want) {
		t.Errorf("svg logo: %+v", got)
	}
}
