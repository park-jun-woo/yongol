//ff:func feature=stoa type=rule control=sequence
//ff:what componentReadsResult — 같은 화면 컴포넌트가 action 결과 키를 읽는지
package stoa

import "github.com/park-jun-woo/stml"

func componentReadsResult(sc *scope, out *stml.Block) bool {
	if out == nil {
		return false
	}
	keys := map[string]bool{}
	refs := []*stml.CtxRef{out.Whole}
	for _, e := range out.Entries {
		refs = append(refs, e.Value.Ref)
	}
	for _, r := range refs {
		if r != nil && len(r.Path) > 0 {
			keys[r.Path[0]] = true
		}
	}
	for _, el := range sc.Elements {
		if el.Kind == stml.KindComponent && el.In != nil && readsResult(stml.Value{Object: el.In.Entries, Ref: el.In.Whole}, keys) {
			return true
		}
	}
	return false
}
