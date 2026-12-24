//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what collectScope — 페이지·레이아웃 하나의 요소에서 op 호출(fetch·action·logout)과 컴포넌트를 문서 순으로 모은다
package stoa

import "github.com/park-jun-woo/stml"

// collectScope adds the elements of one page or layout: fetch and action
// elements and data-logout to Calls, component elements to Comps.
func collectScope(in *input, sc *scope) {
	for _, el := range sc.Elements {
		switch el.Kind {
		case stml.KindFetch:
			in.Calls = append(in.Calls, use{Scope: sc, El: el, Attr: "data-fetch", Name: el.Name, Pos: el.NamePos})
		case stml.KindAction:
			in.Calls = append(in.Calls, use{Scope: sc, El: el, Attr: "data-action", Name: el.Name, Pos: el.NamePos})
		case stml.KindComponent:
			in.Comps = append(in.Comps, use{Scope: sc, El: el, Attr: "data-component", Name: el.Name, Pos: el.NamePos})
		}
		if el.Logout != nil {
			in.Calls = append(in.Calls, use{Scope: sc, El: el, Attr: "data-logout", Name: el.Logout.Name, Pos: el.Logout.Pos})
		}
	}
}
