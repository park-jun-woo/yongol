//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-011 — data-fetch가 GET이 아닌 operation을 부른다
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// stoav011FetchNotGET reports data-fetch naming an operation whose method
// is not GET: a fetch reads (useQuery) and runs on its own whenever its
// inputs are there.
func stoav011FetchNotGET(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		ctx := callContext(u, o, ok)
		if score, _ := policy.CheckingSTOAV011(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     u.Pos,
			Message: `data-fetch "` + u.Name + `" calls ` + opLabel(o) + ", which is not a GET operation",
			Advice:  "Call a non-GET operation with data-action (run by a component event), or name a GET operation here.",
		})
	}
	return out
}
