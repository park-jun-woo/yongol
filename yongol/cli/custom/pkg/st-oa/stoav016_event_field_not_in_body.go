//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-016 — 맨 참조 data-in이 보내는 이벤트 스키마의 속성이 op 요청 본문에 없다(본문 없는 op·자유 본문은 건너뜀)
package stoa

import (
	"maps"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"
)

// stoav016EventFieldNotInBody reports every property of the event payload
// a bare data-in sends that the request body of the operation does not
// have. An operation without a body takes the event only as the trigger,
// and a free-form body takes anything.
func stoav016EventFieldNotInBody(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		body, ev := bodyOf(u, o), bareEvent(in, u)
		if !ok || body == nil || ev == nil {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(ev.Properties)) {
			_, v := property(body, name)
			ctx := callContext(u, o, ok)
			ctx.Set("bodyPropertyMissing", v == missing)
			ctx.Set("bodyFound", body != nil)
			ctx.Set("eventFound", ev != nil)
			if score, _ := policy.CheckingSTOAV016(ctx, nil); score > 0 {
				out = append(out, finding{
					Pos:     u.El.In.Pos,
					Message: `data-action "` + u.Name + `" sends the event field "` + name + `", which is not a request body field of ` + opLabel(o),
					Advice:  "Remove the property from the event schema of the component contract, add it to the request body, or send named fields with a data-in block.",
				})
			}
		}
	}
	return out
}
