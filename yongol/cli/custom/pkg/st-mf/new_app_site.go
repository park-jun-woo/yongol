//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what newAppSite — 한 app 사이트의 페이지·레이아웃 요소에서 토큰이 드는 호출과 세션 쓰기를, 페이지에서 로그인해야 보는 페이지를 모은다
package stmf

import (
	"github.com/park-jun-woo/stml"
)

// newAppSite collects the protected calls and the session writes of the
// elements of every page, then every layout, and the pages whose
// effective access is auth.
func newAppSite(name, mode string, site *stml.Site, protected map[string]bool) *appSite {
	a := &appSite{Name: name, Mode: mode, Site: site}
	for _, p := range site.Pages {
		collectElements(a, p.Elements, protected)
		if p.Access == "auth" {
			a.SignedIn = append(a.SignedIn, pagePos(p))
		}
	}
	for _, l := range site.Layouts {
		collectElements(a, l.Elements, protected)
	}
	return a
}
