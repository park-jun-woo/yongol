//ff:type feature=csst type=model
//ff:what classUse — STML class="…"의 이름 하나(앱, 이름, 위치)
package csst

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// classUse is one class name written in class="…" of a page or layout of
// one app's site, at the name.
type classUse struct {
	App  string
	Name string
	Pos  diagnostic.Pos
}
