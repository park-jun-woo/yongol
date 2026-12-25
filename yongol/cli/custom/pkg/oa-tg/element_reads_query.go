//ff:func feature=oatg type=util control=sequence
//ff:what elementReadsQuery — component·fetch·action 요소의 data-in이 ctx["query"][name]을 읽는지(data-out은 보지 않는다)
package oatg

import (
	"slices"

	"github.com/park-jun-woo/stml"
)

// elementReadsQuery reports whether the data-in entries of el, a component,
// fetch or action element, read ctx["query"][name]. A bare data-in names an
// event key, never a query value.
func elementReadsQuery(el *stml.Element, name string) bool {
	if el == nil || el.In == nil || !slices.Contains([]stml.Kind{stml.KindComponent, stml.KindFetch, stml.KindAction}, el.Kind) {
		return false
	}
	return slices.ContainsFunc(el.In.Entries, func(e stml.Entry) bool { return valueReadsQuery(e.Value, name) })
}
