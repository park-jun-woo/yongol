//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what pageReadsQuery — GET operation과 경로가 같은 STML 페이지가 그 query 매개변수를 읽는지(레이아웃·다른 페이지는 보지 않는다)
package oatg

import (
	"net/http"
	"slices"

	"github.com/park-jun-woo/stml"
)

// pageReadsQuery reports whether name is a query parameter of the GET
// operation o (soleQuery) that an element of a page of site at the route of
// o reads. Layouts are shared by pages and do not count. False for a nil
// site.
func pageReadsQuery(site *stml.Site, o operation, name string) bool {
	if site == nil || o.Method != http.MethodGet || !soleQuery(o, name) {
		return false
	}
	for _, p := range site.Pages {
		if p == nil || !sameRoute(p.Route, o.Route) {
			continue
		}
		if slices.ContainsFunc(p.Elements, func(el *stml.Element) bool { return elementReadsQuery(el, name) }) {
			return true
		}
	}
	return false
}
