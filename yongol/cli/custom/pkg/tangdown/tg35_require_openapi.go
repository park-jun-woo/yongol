//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-035 — `request`·`query` 는 필수다: 다리가 늘 채우고 요청 입력의 필수 여부는 OpenAPI가 정하므로 중복
package tangdown

import (
	"fmt"
	"slices"
)

// openAPIRoots are the context roots the bridge always fills from the
// HTTP request as the OpenAPI operation declares it: whether an input is
// required is OpenAPI's (`required`), never a TANGDOWN 필수다.
var openAPIRoots = []string{rootRequest, rootQuery}

// tg35RequireOpenAPI finds `request` and `query` written as 필수다 in a case
// or an endpoint. The other roots stay allowed: message (the publisher's
// payload), client (headers OpenAPI does not declare), current-claim (the
// token, absent on an op whose authentication is optional), and do outputs.
func tg35RequireOpenAPI(d *Document) []finding {
	var out []finding
	for _, q := range d.requires() {
		if slices.Contains(openAPIRoots, q.Field) {
			out = append(out, finding{At: orLine(q.FieldSpan, q.Line), Message: fmt.Sprintf("%q is required here, but the bridge always fills it from the request; whether a request input is required is OpenAPI's to say (이 값의 필수 여부는 OpenAPI가 정한다)", q.Field), Advice: "Drop this line; mark the inputs the operation needs `required` in OpenAPI"})
		}
	}
	return out
}
