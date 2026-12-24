//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-001 — {{host}} 요청의 경로에 맞는 OpenAPI 경로가 없거나, 그 경로에 요청 메서드가 없다(404·405 기대는 제외)
package huoa

import (
	"fmt"
	"strings"
)

// huoav001NoOperation reports a {{host}} request that calls no OpenAPI
// operation: at the URL when no route matches its path, at the method
// when the matched route has no operation for it. A request that expects
// 404 or 405 tests the router's own answer and is skipped.
func huoav001NoOperation(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		if !unmatchedCall(c) {
			continue
		}
		req := c.Entry.Request
		if c.Route == nil {
			out = append(out, finding{Pos: req.URL.Pos, Message: fmt.Sprintf("%s %s matches no OpenAPI route", req.Method, c.Path), Advice: "correct the request path to an OpenAPI route, or declare the route in OpenAPI"})
			continue
		}
		out = append(out, finding{Pos: req.Pos, Message: fmt.Sprintf("%s %s: OpenAPI route %s has no %s operation (it has %s)", req.Method, c.Path, c.Route.Route, req.Method, strings.Join(routeMethods(in.Operations, c.Route), ", ")), Advice: "use a method the route declares, or declare the operation in OpenAPI"})
	}
	return out
}
