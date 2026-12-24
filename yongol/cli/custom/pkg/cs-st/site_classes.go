//ff:func feature=csst type=util control=iteration dimension=1
//ff:what siteClasses — 한 앱 사이트의 페이지 다음 레이아웃 class 이름을 파일·문서 순으로 모은다
package csst

import "github.com/park-jun-woo/stml"

// siteClasses collects every class="…" name of the pages and then the
// layouts of site, tagged with app.
func siteClasses(app string, site *stml.Site) []classUse {
	var out []classUse
	for _, p := range site.Pages {
		out = append(out, elementClasses(app, p.Elements)...)
	}
	for _, l := range site.Layouts {
		out = append(out, elementClasses(app, l.Elements)...)
	}
	return out
}
