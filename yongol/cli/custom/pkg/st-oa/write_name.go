//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what writeName — 요소의 data-out이 ctx["key"](한 단)를 쓰는가와 그 결과·이벤트 이름(맨 참조 꼴이면 "")
package stoa

import "github.com/park-jun-woo/stml"

// writeName reports whether the data-out of el writes ctx["key"] (one
// step) and under which result or event name; "" for the bare form (the
// whole response body).
func writeName(el *stml.Element, key string) (string, bool) {
	if el.Out == nil {
		return "", false
	}
	if w := el.Out.Whole; w != nil {
		return "", len(w.Path) == 1 && w.Path[0] == key
	}
	for _, e := range el.Out.Entries {
		if r := e.Value.Ref; r != nil && len(r.Path) == 1 && r.Path[0] == key {
			return e.Name, true
		}
	}
	return "", false
}
