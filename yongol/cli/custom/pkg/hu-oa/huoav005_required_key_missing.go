//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-005 — 2xx를 기대하는 JSON 객체 본문에 요청 스키마의 required 속성이 빠졌다
package huoa

import (
	"fmt"
	"strings"
)

// huoav005RequiredKeyMissing reports a JSON object body that expects a
// 2xx status and leaves out properties the request schema requires. A
// body with a placeholder key, a request without a body (HUOAV-004) or an
// operation (HUOAV-001), and any other expectation are skipped.
func huoav005RequiredKeyMissing(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		body := objectBody(c.Entry.Request)
		if c.Op == nil || body == nil {
			continue
		}
		missing := missingKeys(body, requiredNames(requestSchema(c.Op.Op)), expectedClass(c))
		if len(missing) == 0 {
			continue
		}
		out = append(out, finding{Pos: body.Pos, Message: fmt.Sprintf("body leaves out %s, required by the request schema of %s, yet expects %d", strings.Join(missing, ", "), opLabel(*c.Op), c.Entry.Response.Status), Advice: "add the required properties to the body, or expect the status of an incomplete body"})
	}
	return out
}
