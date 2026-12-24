//ff:func feature=generate type=util control=sequence
//ff:what frontendHead — index.html head 값: 제목(title, 없으면 name), 설명, 파비콘(ico, SVG 로고면 svg도)·apple-touch-icon·매니페스트 링크, og 이미지 1200×630
package generate

import (
	"path"
	"strings"

	"github.com/park-jun-woo/stml/react"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// frontendHead is what index.html says in <head> about the site, linking
// the files brandPublic puts in public/: the title (siteTitle), the
// description, favicon.ico (16, 32 and 48), favicon.svg when the logo is
// an SVG, apple-touch-icon.png, site.webmanifest and og-image.png at
// 1200×630. The paths are site-relative.
func frontendHead(md manifest.Metadata) react.Head {
	h := react.Head{
		Title:       siteTitle(md),
		Description: md.Description,
		Icons:       []react.HeadLink{{Rel: "icon", Href: "/favicon.ico", Sizes: "16x16 32x32 48x48"}},
		Manifest:    "/site.webmanifest",
		Image:       &react.HeadImage{URL: "/og-image.png", Width: 1200, Height: 630},
	}
	if strings.ToLower(path.Ext(md.Logo)) == ".svg" {
		h.Icons = append(h.Icons, react.HeadLink{Rel: "icon", Href: "/favicon.svg", Type: "image/svg+xml"})
	}
	h.Icons = append(h.Icons, react.HeadLink{Rel: "apple-touch-icon", Href: "/apple-touch-icon.png", Sizes: "180x180"})
	return h
}
