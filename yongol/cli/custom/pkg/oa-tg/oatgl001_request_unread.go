//ff:func feature=oatg type=rule control=iteration dimension=2
//ff:what OATGL-001 — op가 선언한 요청 입력(매개변수·본문 속성)을 그 업무가 보는 어느 TANGDOWN 문서도, 같은 경로의 STML 페이지도 읽지 않는다(OATGV-001의 반대 방향, 구 S-51)
package oatg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/oa-tg/internal/oatg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oatgl001RequestUnread reports, at the endpoint of each operation document,
// every request input its operation declares (inputNames) that no read it
// sees matches (fold): neither its own document nor the shared rules and
// cases of its folder and the resource documents read it. A read of the
// whole request or query root reads them all. A query parameter the STML
// page of the operation reads (pageReadsQuery) is not reported either.
func oatgl001RequestUnread(in *input) []finding {
	var out []finding
	for _, e := range in.Endpoints {
		read, whole := readNames(e, in.Uses)
		reads := foldedNames(read)
		for _, n := range inputNames(*e.Op) {
			ctx := tangine.NewContext()
			ctx.Set("name", fold(n))
			ctx.Set("reads", reads)
			ctx.Set("whole", whole)
			ctx.Set("retired", retiredBodyInput(*e.Op, n))
			if score, _ := policy.CheckingOATGL001(ctx, nil); score <= 0 || pageReadsQuery(in.Site, *e.Op, n) {
				continue
			}
			out = append(out, finding{Pos: e.Pos,
				Message: fmt.Sprintf("request input %q of %s is read by no TANGDOWN document", n, opLabel(*e.Op)),
				Advice:  "read it (its kebab form under 맥락[\"request\"]) where the flow needs it, or drop it from the OpenAPI operation"})
		}
	}
	return out
}
