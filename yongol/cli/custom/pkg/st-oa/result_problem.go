//ff:func feature=stoa type=util control=selection
//ff:what resultProblem — data-out 결과 하나("" = 응답 본문 전체)를 op의 2xx 응답에서 읽을 수 없는 까닭. 읽을 수 있으면 ""
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// resultProblem says why the data-out result name ("" for the whole
// body) cannot be read from the 2xx response of o: there is no 2xx body,
// or the body has no such top-level field. "" when it can be read or the
// body is free-form.
func resultProblem(u use, o operation, name string) string {
	s, ok := responseSchema(o.Op)
	_, v := property(s, name)
	ctx := callContext(u, o, true)
	ctx.Set("outputReported", u.El.Out != nil)
	ctx.Set("bodyFound", ok)
	ctx.Set("responsePropertyMissing", v == missing)
	ctx.Set("outputName", name)
	if score, _ := policy.CheckingSTOAV017(ctx, nil); score <= 0 {
		return ""
	}
	if !ok {
		return opLabel(o) + " has no 2xx response body"
	}
	return "it is not a field of the 2xx response of " + opLabel(o)
}
