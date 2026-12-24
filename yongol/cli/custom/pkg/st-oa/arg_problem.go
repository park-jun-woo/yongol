//ff:func feature=stoa type=util control=selection
//ff:what argProblem — data-in 이름 하나가 op 인자가 아닌 까닭(경로·쿼리 매개변수, action이면 요청 본문 맨 위 필드도 인자). 인자면 ""
package stoa

import policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"

// argProblem says why the data-in name of u is not an argument of o: a
// fetch takes path and query parameters, an action also the top-level
// fields of its request body. "" when it is an argument or the body is
// free-form.
func argProblem(u use, o operation, name string) string {
	s, hasBody := requestSchema(o.Op)
	_, v := property(s, name)
	ctx := callContext(u, o, true)
	ctx.Set("parameterFound", paramOf(o, name) != nil)
	ctx.Set("bodyFound", hasBody)
	ctx.Set("propertyMissing", v == missing)
	if score, _ := policy.CheckingSTOAV013(ctx, nil); score <= 0 {
		return ""
	}
	switch {
	case u.Attr == "data-fetch":
		return "it is not a path or query parameter of " + opLabel(o)
	case !hasBody:
		return "it is not a path or query parameter of " + opLabel(o) + ", which has no request body"
	default:
		return "it is neither a path or query parameter nor a request body field of " + opLabel(o)
	}
}
