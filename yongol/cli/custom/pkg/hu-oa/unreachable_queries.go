//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what unreachableQueries — jsonpath 질의 중 응답 스키마에서 닿지 않는 것마다 발견 하나(질의 위치)
package huoa

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/hu-oa/internal/huoa"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unreachableQueries returns a finding at each query of qs whose plain
// path walks out of s (walkSchema). A path with a placeholder or not
// rooted at "$" is not judged. c names the operation and status.
func unreachableQueries(qs []hurl.Query, s *openapi3.Schema, c call) []finding {
	var out []finding
	for _, q := range qs {
		p, ok := queryPath(q)
		steps, rooted := jsonPathSteps(p)
		ctx := tangine.NewContext()
		ctx.Set("firstMissingStep", walkSchema(s, steps))
		ctx.Set("staticPath", ok)
		ctx.Set("rooted", rooted)
		ctx.Set("responseSchema", s != nil)
		if score, _ := policy.CheckingHUOAV006(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: q.Pos, Message: fmt.Sprintf("jsonpath %q reads a field the %d response schema of %s does not have", p, c.Entry.Response.Status, opLabel(*c.Op)), Advice: "query a field the response schema declares, or declare the field in OpenAPI"})
	}
	return out
}
