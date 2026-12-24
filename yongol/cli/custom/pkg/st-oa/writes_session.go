//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what writesSession — action data-out 블록이 ctx["session"]에 쓰는가(맨 참조 꼴 포함, 로그인 action의 표시)
package stoa

import "github.com/park-jun-woo/stml"

// writesSession reports whether an action data-out block writes under
// ctx["session"], in the bare form or in any entry: the sign of a sign-in
// action, which keeps the session it receives.
func writesSession(out *stml.Block) bool {
	if out == nil {
		return false
	}
	refs := []*stml.CtxRef{out.Whole}
	for _, e := range out.Entries {
		refs = append(refs, e.Value.Ref)
	}
	for _, r := range refs {
		if r != nil && len(r.Path) > 0 && r.Path[0] == stml.KeySession {
			return true
		}
	}
	return false
}
