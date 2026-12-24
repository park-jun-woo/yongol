//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-012 — data-action·data-logout이 GET operation을 부른다
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// stoav012ActionGET reports data-action or data-logout naming a GET
// operation: an action changes something and runs on a user event; a
// read is a data-fetch.
func stoav012ActionGET(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		ctx := callContext(u, o, ok)
		if score, _ := policy.CheckingSTOAV012(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     u.Pos,
			Message: u.Attr + ` "` + u.Name + `" calls ` + opLabel(o) + ", which is a GET operation",
			Advice:  "Read with data-fetch, or name the non-GET operation that makes the change.",
		})
	}
	return out
}
