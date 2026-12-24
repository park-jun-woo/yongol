//ff:type feature=tgmo type=model
//ff:what document — TANGDOWN 문서 하나의 경로, do 호출, 맥락 경로 참조, 판정하는 자원 전이
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// document is one parsed TANGDOWN document: its do and undo statements in
// source order, the context paths it reads and, for a flow document,
// the resource transitions it judges (a checking node or do condition
// on a "From → To" case of a resource document; TGMOV-011) and the
// resource tables it judges a transition case of, directly or through a
// case of its folder or of the resource documents (Judged; TGMOL-001).
type document struct {
	Path   string
	Calls  []call
	Refs   []tangdown.Reference
	Moves  []tangdown.CheckRef
	Judged map[string]bool
}
