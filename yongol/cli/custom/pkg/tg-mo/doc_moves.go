//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what docMoves — 앱 전체 사안 판정 중 그 문서가 자원 전이 사안(A → B)을 판정하는 것들
package tgmo

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// docMoves returns the checks of refs (Set.Checks) made in the document
// at path whose target is a transition case of a resource document.
func docMoves(refs []tangdown.CheckRef, path string) []tangdown.CheckRef {
	var out []tangdown.CheckRef
	for _, r := range refs {
		if r.Pos.File == path && r.Kind == tangdown.CaseTransition && r.Table != "" {
			out = append(out, r)
		}
	}
	return out
}
