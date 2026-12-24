//ff:type feature=stoa type=model
//ff:what use — 페이지·레이아웃 요소 하나가 적은 op 이름(data-fetch·data-action·data-logout) 또는 컴포넌트 이름(data-component)과 그 ctx 범위
package stoa

import (
	"github.com/park-jun-woo/stml"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// use is one element that names an operation (data-fetch, data-action,
// data-logout) or a component (data-component). Scope is the page or
// layout it is in: its ctx keys are written by the elements of the same
// file only.
type use struct {
	Scope *scope
	El    *stml.Element
	Attr  string         // data-fetch, data-action, data-logout or data-component
	Name  string         // the operationId or the component name
	Pos   diagnostic.Pos // the value of Attr
}
