//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-021 — GET 아닌 op를 부르는 data-action에 data-redirect가 없다(면제: 세션 저장, 컴포넌트의 결과 처리, 명시적 재조회)
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// stoav021ActionNoRedirect reports a data-action calling a non-GET
// operation without data-redirect: where the screen goes after the change
// is the author's decision, not the generator's. Session writes, local result handling
// and explicit invalidation are also success paths. An unknown operation is
// STOAV-010 and a GET one STOAV-012.
func stoav021ActionNoRedirect(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		ctx := callContext(u, o, ok)
		ctx.Set("redirect", u.El.Redirect != nil)
		ctx.Set("successHandler", handlesSuccess(u.El, u.Scope))
		if score, _ := policy.CheckingSTOAV021(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     u.Pos,
			Message: `data-action "` + u.Name + `" calls ` + opLabel(o) + " but names no data-redirect page to go to after it succeeds",
			Advice:  `Write data-redirect="<page>" or handle the result in a component, save the session or invalidate a fetch.`,
		})
	}
	return out
}
