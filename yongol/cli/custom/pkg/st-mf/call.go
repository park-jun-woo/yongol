//ff:type feature=stmf type=model
//ff:what call — 페이지·레이아웃의 op 호출 하나(fetch, action, data-logout)
package stmf

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// call is one operation call of a page or layout: a fetch, an action or a
// data-logout, at the position of its operation name.
type call struct {
	Op  string
	Pos diagnostic.Pos
}
