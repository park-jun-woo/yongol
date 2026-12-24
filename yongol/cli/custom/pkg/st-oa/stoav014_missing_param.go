//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-014 — fetch·action이 op의 필수 경로·쿼리 매개변수를 data-in으로 채우지 않는다(맨 참조 꼴·data-in 없음 포함)
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// stoav014MissingParam reports every path parameter and required query
// parameter of the operation that the data-in block of a fetch or action
// does not name. The bare form and an absent data-in fill no parameter.
func stoav014MissingParam(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		if !ok {
			continue
		}
		names := entryNames(u.El.In)
		for _, p := range opParams(o) {
			ctx := callContext(u, o, ok)
			ctx.Set("location", p.In)
			ctx.Set("required", p.Required)
			ctx.Set("inputFound", names[p.Name])
			if score, _ := policy.CheckingSTOAV014(ctx, nil); score > 0 {
				out = append(out, finding{
					Pos:     u.Pos,
					Message: u.Attr + ` "` + u.Name + `" does not fill the required ` + p.In + ` parameter "` + p.Name + `" of ` + opLabel(o),
					Advice:  `Add it to data-in: data-in='{` + p.Name + `: ctx["route"]["` + p.Name + `"], …}' (or another ctx value).`,
				})
			}
		}
	}
	return out
}
