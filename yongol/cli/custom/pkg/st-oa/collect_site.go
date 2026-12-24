//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what collectSite — 한 app 사이트의 페이지·레이아웃(각각 ctx 하나)과 컴포넌트 계약을 입력에 모은다
package stoa

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/stml"
)

// collectSite collects the pages, then the layouts (each its own ctx
// scope), then the component contracts (by name) of one app's site.
func collectSite(in *input, app string, site *stml.Site) {
	for _, p := range site.Pages {
		collectScope(in, &scope{App: app, Elements: p.Elements, Contracts: site.Components})
	}
	for _, l := range site.Layouts {
		collectScope(in, &scope{App: app, Elements: l.Elements, Contracts: site.Components})
	}
	for _, name := range slices.Sorted(maps.Keys(site.Components)) {
		in.Contracts = append(in.Contracts, contractUse{App: app, Contract: site.Components[name]})
	}
}
